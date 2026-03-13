package engine

import (
	"context"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// forwardByEdges 按当前节点的出边推进到下游节点。
func (e *Engine) forwardByEdges(ctx context.Context, tx *gorm.DB, instance model.RuInstance, currentNode model.RuInstanceNode, fromNodeCode string, routeNodeCode string) error {
	g, err := e.loadGraph(ctx, tx, instance.DefVersionID)
	if err != nil {
		return err
	}
	edges := g.outgoing[routeNodeCode]
	if len(edges) == 0 {
		return model.ErrEdgeNotFound
	}

	current := make([]string, 0, len(instance.CurrentNodeCodes))
	for _, code := range instance.CurrentNodeCodes {
		if code != currentNode.NodeCode {
			current = append(current, code)
		}
	}
	instance.CurrentNodeCodes = current
	if err := e.repos.RuInstances.Update(ctx, tx, instance); err != nil {
		return err
	}

	// 第一版先按出边顺序依次推进，下游节点类型在 activateNode 中继续处理。
	for _, edge := range edges {
		targetNode, ok := g.nodes[edge.ToNodeCode]
		if !ok {
			return model.ErrNodeNotFound
		}
		if err := e.activateNode(ctx, tx, instance, targetNode, fromNodeCode, map[string]any{}, "", "", "", constants.TransitionTypeAutoForward, 0); err != nil {
			return err
		}
	}
	return nil
}
