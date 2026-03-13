package engine

import (
	"context"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// CreateDef 创建流程定义主记录。
func (e *Engine) CreateDef(ctx context.Context, in model.CreateDefInput) (model.Deployment, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" {
		return model.Deployment{}, model.ErrInvalidArgument
	}
	tenantID, err := currentTenantID(ctx)
	if err != nil {
		return model.Deployment{}, err
	}

	out, err := e.repos.Defs.Create(ctx, e.db, model.Deployment{
		TenantID:  tenantID,
		Code:      in.Code,
		Name:      in.Name,
		Category:  in.Category,
		Remark:    in.Remark,
		Status:    constants.DefStatusDraft,
		CreatedBy: in.CreatedBy,
		UpdatedBy: in.CreatedBy,
	})
	if err != nil {
		return model.Deployment{}, err
	}
	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.def.created", "code", out.Code, "id", out.ID)
	}
	return out, nil
}

// PublishDef 发布新的流程版本。
func (e *Engine) PublishDef(ctx context.Context, in model.PublishDefInput) (model.ProcDef, error) {
	if in.DeploymentCode == "" || len(in.Nodes) == 0 {
		return model.ProcDef{}, model.ErrInvalidArgument
	}
	tenantID, err := currentTenantID(ctx)
	if err != nil {
		return model.ProcDef{}, err
	}

	var out model.ProcDef
	err = e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		deployment, err := e.repos.Defs.GetByCode(ctx, tx, in.DeploymentCode)
		if err != nil {
			return err
		}

		maxRev, err := e.repos.DefVersions.GetMaxRev(ctx, tx, deployment.ID)
		if err != nil {
			return err
		}

		// 先停用旧版本，避免把刚创建的新版本一起更新掉。
		if err := e.repos.DefVersions.DeactivateByDeploymentID(ctx, tx, deployment.ID); err != nil {
			return err
		}

		now := time.Now()
		procDef, err := e.repos.DefVersions.Create(ctx, tx, model.ProcDef{
			TenantID:     tenantID,
			DeploymentID: deployment.ID,
			Rev:          maxRev + 1,
			Status:       constants.DefStatusActive,
			SchemaJSON:   model.JSONMap(in.SchemaJSON),
			PublishedBy:  in.PublishedBy,
			PublishedAt:  &now,
			CreatedBy:    in.PublishedBy,
			UpdatedBy:    in.PublishedBy,
		})
		if err != nil {
			return err
		}

		nodes := make([]model.Node, 0, len(in.Nodes))
		for _, node := range in.Nodes {
			node.TenantID = tenantID
			node.DeploymentID = deployment.ID
			node.ProcDefID = procDef.ID
			nodes = append(nodes, node)
		}

		edges := make([]model.Edge, 0, len(in.Edges))
		for _, edge := range in.Edges {
			edge.TenantID = tenantID
			edge.DeploymentID = deployment.ID
			edge.ProcDefID = procDef.ID
			edges = append(edges, edge)
		}

		// 先停用旧版本，再写入新版本下的节点与连线。
		if err := e.repos.Nodes.BatchCreate(ctx, tx, nodes); err != nil {
			return err
		}
		if err := e.repos.Edges.BatchCreate(ctx, tx, edges); err != nil {
			return err
		}
		procDef.SchemaJSON = buildProcDefSchema(nodes, edges, in.SchemaJSON)
		if err := tx.WithContext(ctx).
			Model(&model.ProcDef{}).
			Where("id = ?", procDef.ID).
			Update("schema_json", procDef.SchemaJSON).Error; err != nil {
			return err
		}
		if err := e.repos.Defs.UpdateCurrentProcDef(ctx, tx, deployment.ID, procDef.ID, in.PublishedBy); err != nil {
			return err
		}

		procDef.DeploymentCode = deployment.Code
		procDef.DeploymentName = deployment.Name
		procDef.Nodes = nodes
		procDef.Edges = edges
		out = procDef
		return nil
	})
	if err != nil {
		return model.ProcDef{}, err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.def.published", "code", out.DeploymentCode, "rev", out.Rev)
	}
	return out, nil
}

// ListDefs 查询指定作用域下的流程部署。
func (e *Engine) ListDefs(ctx context.Context, code string) ([]model.Deployment, error) {
	return e.repos.Defs.List(ctx, e.db, code)
}

// ListProcDefs 查询指定作用域下的流程定义版本。
func (e *Engine) ListProcDefs(ctx context.Context, deploymentCode string) ([]model.ProcDef, error) {
	deployments, err := e.repos.Defs.List(ctx, e.db, deploymentCode)
	if err != nil {
		return nil, err
	}
	out := make([]model.ProcDef, 0)
	for _, deployment := range deployments {
		procDefs, err := e.repos.DefVersions.ListByDeploymentID(ctx, e.db, deployment.ID)
		if err != nil {
			return nil, err
		}
		for idx := range procDefs {
			procDefs[idx].DeploymentCode = deployment.Code
			procDefs[idx].DeploymentName = deployment.Name
		}
		out = append(out, procDefs...)
	}
	return out, nil
}

// buildProcDefSchema 组装流程定义快照，便于直接查看某一版完整结构。
func buildProcDefSchema(nodes []model.Node, edges []model.Edge, meta map[string]any) model.JSONMap {
	nodeItems := make([]map[string]any, 0, len(nodes))
	for _, node := range nodes {
		nodeItems = append(nodeItems, map[string]any{
			"node_code":         node.NodeCode,
			"node_name":         node.NodeName,
			"node_type":         node.NodeType,
			"gateway_mode":      node.GatewayMode,
			"assignee_type":     node.AssigneeType,
			"assignee_value":    node.AssigneeValue,
			"allow_free_reject": node.AllowFreeReject,
			"node_config":       node.NodeConfig,
			"sort_no":           node.SortNo,
		})
	}

	edgeItems := make([]map[string]any, 0, len(edges))
	for _, edge := range edges {
		edgeItems = append(edgeItems, map[string]any{
			"from_node_code": edge.FromNodeCode,
			"to_node_code":   edge.ToNodeCode,
			"edge_type":      edge.EdgeType,
			"condition_expr": edge.ConditionExpr,
			"priority":       edge.Priority,
			"edge_name":      edge.EdgeName,
		})
	}

	schema := model.JSONMap{
		"nodes": nodeItems,
		"edges": edgeItems,
	}
	if len(meta) > 0 {
		schema["meta"] = meta
	}
	return schema
}
