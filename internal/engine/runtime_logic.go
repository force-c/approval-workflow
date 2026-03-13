package engine

import (
	"context"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// handleExclusiveGateway 计算排他网关条件，只命中第一条满足条件的出边。
func (e *Engine) handleExclusiveGateway(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	g, err := e.loadGraph(ctx, tx, instance.DefVersionID)
	if err != nil {
		return err
	}
	edges := g.outgoing[node.NodeCode]
	for _, edge := range edges {
		matched, err := evaluateExpression(edge.ConditionExpr, instance.Variables)
		if err != nil {
			return err
		}
		if !matched {
			continue
		}
		if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
			return err
		}
		target, ok := g.nodes[edge.ToNodeCode]
		if !ok {
			return model.ErrNodeNotFound
		}
		return e.activateNode(ctx, tx, instance, target, node.NodeCode, map[string]any{}, "", "", "", constants.TransitionTypeAutoForward, 0)
	}
	return model.ErrNoMatchedEdge
}

// handleParallelSplit 把并行分叉节点完成后推进到多个下游。
func (e *Engine) handleParallelSplit(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
		return err
	}
	return e.forwardByEdges(ctx, tx, instance, instanceNode, node.NodeCode, node.NodeCode)
}

// handleParallelJoin 在所有上游分支都完成后再继续往下推进。
func (e *Engine) handleParallelJoin(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	g, err := e.loadGraph(ctx, tx, instance.DefVersionID)
	if err != nil {
		return err
	}
	incoming := g.incoming[node.NodeCode]
	nodeCodes := make([]string, 0, len(incoming))
	for _, edge := range incoming {
		nodeCodes = append(nodeCodes, edge.FromNodeCode)
	}
	count, err := e.repos.RuInstanceNodes.CountCompletedByNodeCodes(ctx, tx, instance.ID, nodeCodes)
	if err != nil {
		return err
	}
	if count < int64(len(nodeCodes)) {
		return e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusPending)
	}
	if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
		return err
	}
	return e.forwardByEdges(ctx, tx, instance, instanceNode, node.NodeCode, node.NodeCode)
}
