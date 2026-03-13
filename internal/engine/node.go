package engine

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// loadGraph 加载某个版本下的节点和连线，并整理为内存邻接表。
func (e *Engine) loadGraph(ctx context.Context, tx *gorm.DB, versionID int64) (graph, error) {
	nodes, err := e.repos.Nodes.ListByVersionID(ctx, tx, versionID)
	if err != nil {
		return graph{}, err
	}
	edges, err := e.repos.Edges.ListByVersionID(ctx, tx, versionID)
	if err != nil {
		return graph{}, err
	}

	g := graph{
		nodes:    make(map[string]model.Node, len(nodes)),
		outgoing: make(map[string][]model.Edge),
		incoming: make(map[string][]model.Edge),
	}
	for _, node := range nodes {
		g.nodes[node.NodeCode] = node
	}
	for _, edge := range edges {
		g.outgoing[edge.FromNodeCode] = append(g.outgoing[edge.FromNodeCode], edge)
		g.incoming[edge.ToNodeCode] = append(g.incoming[edge.ToNodeCode], edge)
	}
	for code := range g.outgoing {
		sort.Slice(g.outgoing[code], func(i, j int) bool {
			return g.outgoing[code][i].Priority < g.outgoing[code][j].Priority
		})
	}
	return g, nil
}

// findStartNode 找到流程定义中的开始节点。
func (e *Engine) findStartNode(g graph) (model.Node, error) {
	for _, node := range g.nodes {
		if node.NodeType == constants.NodeTypeStart {
			return node, nil
		}
	}
	return model.Node{}, model.ErrStartNodeNotFound
}

// activateNode 记录一次节点进入，并根据节点类型继续执行后续动作。
func (e *Engine) activateNode(ctx context.Context, tx *gorm.DB, instance model.RuInstance, node model.Node, fromNodeCode string, nodeVariables map[string]any, operatorID string, operatorName string, comment string, transitionType string, taskID int64) error {
	now := time.Now()
	instanceNode, err := e.repos.RuInstanceNodes.Create(ctx, tx, model.RuInstanceNode{
		TenantID:      instance.TenantID,
		InstanceID:    instance.ID,
		ProcDefID:     instance.ProcDefID,
		NodeCode:      node.NodeCode,
		NodeName:      node.NodeName,
		NodeType:      node.NodeType,
		FromNodeCode:  fromNodeCode,
		Status:        constants.InstanceNodeStatusActive,
		NodeVariables: model.JSONMap(nodeVariables),
		ActivatedAt:   &now,
		BatchNo:       fmt.Sprintf("%d", now.UnixNano()),
	})
	if err != nil {
		return err
	}

	if _, err := e.repos.RuTransitions.Create(ctx, tx, model.RuTransition{
		TenantID:          instance.TenantID,
		InstanceID:        instance.ID,
		InstanceNodeID:    instanceNode.ID,
		TaskID:            taskID,
		TransitionType:    transitionType,
		FromNodeCode:      fromNodeCode,
		ToNodeCode:        node.NodeCode,
		OperatorID:        operatorID,
		OperatorName:      operatorName,
		Comment:           comment,
		VariablesSnapshot: instance.Variables,
	}); err != nil {
		return err
	}

	switch node.NodeType {
	case constants.NodeTypeUserTask:
		return e.createUserTasks(ctx, tx, instance, instanceNode, node)
	case constants.NodeTypeExclusiveGateway:
		return e.handleExclusiveGateway(ctx, tx, instance, instanceNode, node)
	case constants.NodeTypeParallelGateway:
		if node.GatewayMode == constants.GatewayModeJoin {
			return e.handleParallelJoin(ctx, tx, instance, instanceNode, node)
		}
		return e.handleParallelSplit(ctx, tx, instance, instanceNode, node)
	case constants.NodeTypeEnd:
		return e.finishInstance(ctx, tx, instance, instanceNode)
	case constants.NodeTypeStart:
		return e.completeAndForward(ctx, tx, instance, instanceNode, node)
	default:
		return model.ErrNodeNotFound
	}
}

// completeNode 标记一次实例节点访问已结束。
func (e *Engine) completeNode(ctx context.Context, tx *gorm.DB, node model.RuInstanceNode, status string) error {
	now := time.Now()
	node.Status = status
	node.FinishedAt = &now
	return e.repos.RuInstanceNodes.Update(ctx, tx, node)
}

// completeAndForward 用于开始节点这类无需人工处理的自动推进场景。
func (e *Engine) completeAndForward(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
		return err
	}
	return e.forwardByEdges(ctx, tx, instance, instanceNode, node.NodeCode, node.NodeCode)
}
