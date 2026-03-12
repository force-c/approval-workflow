package engine

import (
	"context"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// StartInstance 发起流程实例并推进到第一个可处理节点。
func (e *Engine) StartInstance(ctx context.Context, in model.StartInstanceInput) (model.Instance, error) {
	if in.DefCode == "" || in.StarterID == "" {
		return model.Instance{}, model.ErrInvalidArgument
	}

	var out model.Instance
	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		def, err := e.repos.Defs.GetByCode(ctx, tx, in.DefCode)
		if err != nil {
			return err
		}
		version, err := e.repos.DefVersions.GetCurrentByDefID(ctx, tx, def.ID)
		if err != nil {
			return err
		}
		g, err := e.loadGraph(ctx, tx, version.ID)
		if err != nil {
			return err
		}
		startNode, err := e.findStartNode(g)
		if err != nil {
			return err
		}

		instance, err := e.repos.Instances.Create(ctx, tx, model.Instance{
			DefID:            def.ID,
			DefVersionID:     version.ID,
			DefCode:          def.Code,
			DefName:          def.Name,
			VersionNo:        version.VersionNo,
			BusinessKey:      in.BusinessKey,
			Title:            in.Title,
			StarterID:        in.StarterID,
			StarterName:      in.StarterName,
			Status:           constants.InstanceStatusRunning,
			CurrentNodeCodes: []string{},
			Variables:        in.Variables,
			StartedAt:        time.Now(),
		})
		if err != nil {
			return err
		}

		if err := e.activateNode(ctx, tx, instance, startNode, "", map[string]any{}, in.StarterID, in.StarterName, "", constants.TransitionTypeStart, 0); err != nil {
			return err
		}

		// 重新读取一次，拿到推进后的当前节点状态。
		out, err = e.repos.Instances.GetByID(ctx, tx, instance.ID)
		return err
	})
	if err != nil {
		return model.Instance{}, err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.instance.started", "instance_id", out.ID, "def_code", out.DefCode)
	}
	return out, nil
}

// GetInstanceDetail 查询实例运行明细。
func (e *Engine) GetInstanceDetail(ctx context.Context, instanceID int64) (model.InstanceDetail, error) {
	instance, err := e.repos.Instances.GetByID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	nodes, err := e.repos.InstanceNodes.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	tasks, err := e.repos.Tasks.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	transitions, err := e.repos.Transitions.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	return model.InstanceDetail{
		Instance:    instance,
		Nodes:       nodes,
		Tasks:       tasks,
		Transitions: transitions,
	}, nil
}

// finishInstance 把实例推进到完成态并清空当前活跃节点。
func (e *Engine) finishInstance(ctx context.Context, tx *gorm.DB, instance model.Instance, instanceNode model.InstanceNode) error {
	if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
		return err
	}
	now := time.Now()
	instance.Status = constants.InstanceStatusCompleted
	instance.CurrentNodeCodes = []string{}
	instance.EndedAt = &now
	return e.repos.Instances.Update(ctx, tx, instance)
}
