package engine

import (
	"context"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// CreateDef 创建流程定义主记录。
func (e *Engine) CreateDef(ctx context.Context, in model.CreateDefInput) (model.Def, error) {
	if in.Code == "" || in.Name == "" || in.CreatedBy == "" {
		return model.Def{}, model.ErrInvalidArgument
	}

	out, err := e.repos.Defs.Create(ctx, e.db, model.Def{
		Code:      in.Code,
		Name:      in.Name,
		Category:  in.Category,
		Remark:    in.Remark,
		Status:    constants.DefStatusDraft,
		CreatedBy: in.CreatedBy,
		UpdatedBy: in.CreatedBy,
	})
	if err != nil {
		return model.Def{}, err
	}
	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.def.created", "code", out.Code, "id", out.ID)
	}
	return out, nil
}

// PublishDef 发布新的流程版本。
func (e *Engine) PublishDef(ctx context.Context, in model.PublishDefInput) (model.DefVersion, error) {
	if in.DefCode == "" || len(in.Nodes) == 0 {
		return model.DefVersion{}, model.ErrInvalidArgument
	}

	var out model.DefVersion
	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		def, err := e.repos.Defs.GetByCode(ctx, tx, in.DefCode)
		if err != nil {
			return err
		}

		versionNo, err := e.repos.DefVersions.GetMaxVersionNo(ctx, tx, def.ID)
		if err != nil {
			return err
		}

		// 先停用旧版本，避免把刚创建的新版本一起更新掉。
		if err := e.repos.DefVersions.DeactivateByDefID(ctx, tx, def.ID); err != nil {
			return err
		}

		now := time.Now()
		version, err := e.repos.DefVersions.Create(ctx, tx, model.DefVersion{
			DefID:       def.ID,
			VersionNo:   versionNo + 1,
			Status:      constants.DefStatusActive,
			SchemaJSON:  model.JSONMap(in.SchemaJSON),
			PublishedBy: in.PublishedBy,
			PublishedAt: &now,
			CreatedBy:   in.PublishedBy,
			UpdatedBy:   in.PublishedBy,
		})
		if err != nil {
			return err
		}

		nodes := make([]model.Node, 0, len(in.Nodes))
		for _, node := range in.Nodes {
			node.DefVersionID = version.ID
			nodes = append(nodes, node)
		}

		edges := make([]model.Edge, 0, len(in.Edges))
		for _, edge := range in.Edges {
			edge.DefVersionID = version.ID
			edges = append(edges, edge)
		}

		// 先停用旧版本，再写入新版本下的节点与连线。
		if err := e.repos.Nodes.BatchCreate(ctx, tx, nodes); err != nil {
			return err
		}
		if err := e.repos.Edges.BatchCreate(ctx, tx, edges); err != nil {
			return err
		}
		if err := e.repos.Defs.UpdateCurrentVersion(ctx, tx, def.ID, version.ID, version.VersionNo, in.PublishedBy); err != nil {
			return err
		}

		version.DefCode = def.Code
		version.DefName = def.Name
		version.Nodes = nodes
		version.Edges = edges
		out = version
		return nil
	})
	if err != nil {
		return model.DefVersion{}, err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.def.published", "code", out.DefCode, "version", out.VersionNo)
	}
	return out, nil
}
