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
	if in.DeploymentCode == "" || in.StarterID == "" {
		return model.Instance{}, model.ErrInvalidArgument
	}
	tenantID, err := currentTenantID(ctx)
	if err != nil {
		return model.Instance{}, err
	}

	var out model.RuInstance
	err = e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		deployment, err := e.repos.Defs.GetByCode(ctx, tx, in.DeploymentCode)
		if err != nil {
			return err
		}
		procDef, err := e.repos.DefVersions.GetCurrentByDeploymentID(ctx, tx, deployment.ID)
		if err != nil {
			return err
		}
		g, err := e.loadGraph(ctx, tx, procDef.ID)
		if err != nil {
			return err
		}
		startNode, err := e.findStartNode(g)
		if err != nil {
			return err
		}

		instance, err := e.repos.RuInstances.Create(ctx, tx, model.RuInstance{
			TenantID:         tenantID,
			DeploymentID:     deployment.ID,
			ProcDefID:        procDef.ID,
			ProcDefCode:      deployment.Code,
			ProcDefName:      deployment.Name,
			ProcDefRev:       procDef.Rev,
			BusinessKey:      in.BusinessKey,
			Name:             in.Name,
			StarterID:        in.StarterID,
			StarterName:      in.StarterName,
			Status:           constants.InstanceStatusRunning,
			CurrentNodeCodes: model.JSONStrings{},
			Variables:        model.JSONMap(in.Variables),
			StartedAt:        time.Now(),
		})
		if err != nil {
			return err
		}

		if err := e.activateNode(ctx, tx, instance, startNode, "", map[string]any{}, in.StarterID, in.StarterName, "", constants.TransitionTypeStart, 0); err != nil {
			return err
		}

		// 重新读取一次，拿到推进后的当前节点状态。
		out, err = e.repos.RuInstances.GetByID(ctx, tx, instance.ID)
		return err
	})
	if err != nil {
		return model.Instance{}, err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.instance.started", "instance_id", out.ID, "proc_def_code", out.ProcDefCode)
	}
	return toInstance(out), nil
}

// GetInstanceDetail 查询实例运行明细。
func (e *Engine) GetInstanceDetail(ctx context.Context, instanceID int64) (model.InstanceDetail, error) {
	if instance, err := e.repos.RuInstances.GetByID(ctx, e.db, instanceID); err == nil {
		nodes, err := e.repos.RuInstanceNodes.ListByInstanceID(ctx, e.db, instanceID)
		if err != nil {
			return model.InstanceDetail{}, err
		}
		tasks, err := e.repos.RuTasks.ListByInstanceID(ctx, e.db, instanceID)
		if err != nil {
			return model.InstanceDetail{}, err
		}
		transitions, err := e.repos.RuTransitions.ListByInstanceID(ctx, e.db, instanceID)
		if err != nil {
			return model.InstanceDetail{}, err
		}
		return model.InstanceDetail{
			Instance:    toInstance(instance),
			Nodes:       toInstanceNodesFromRu(nodes),
			Tasks:       toTasksFromRu(tasks),
			Transitions: toTransitionsFromRu(transitions),
		}, nil
	} else if err != model.ErrInstanceNotFound {
		return model.InstanceDetail{}, err
	}

	instance, err := e.repos.HiInstances.GetByID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	nodes, err := e.repos.HiInstanceNodes.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	tasks, err := e.repos.HiTasks.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	transitions, err := e.repos.HiTransitions.ListByInstanceID(ctx, e.db, instanceID)
	if err != nil {
		return model.InstanceDetail{}, err
	}
	return model.InstanceDetail{
		Instance:    toInstanceFromHi(instance),
		Nodes:       toInstanceNodesFromHi(nodes),
		Tasks:       toTasksFromHi(tasks),
		Transitions: toTransitionsFromHi(transitions),
	}, nil
}

// ListInstanceTasks 查询实例关联的任务列表，自动兼容运行态与历史态。
func (e *Engine) ListInstanceTasks(ctx context.Context, instanceID int64) ([]model.Task, error) {
	detail, err := e.GetInstanceDetail(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	return detail.Tasks, nil
}

// ListInstanceTransitions 查询实例关联的流转轨迹，自动兼容运行态与历史态。
func (e *Engine) ListInstanceTransitions(ctx context.Context, instanceID int64) ([]model.Transition, error) {
	detail, err := e.GetInstanceDetail(ctx, instanceID)
	if err != nil {
		return nil, err
	}
	return detail.Transitions, nil
}

// finishInstance 把实例推进到完成态并清空当前活跃节点。
func (e *Engine) finishInstance(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode) error {
	if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
		return err
	}
	now := time.Now()
	instance.Status = constants.InstanceStatusCompleted
	instance.CurrentNodeCodes = model.JSONStrings{}
	instance.EndedAt = &now
	if err := e.repos.RuInstances.Update(ctx, tx, instance); err != nil {
		return err
	}
	return e.archiveInstance(ctx, tx, instance.ID)
}

// archiveInstance 把结束实例从运行时表迁移到历史表。
func (e *Engine) archiveInstance(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	instance, err := e.repos.RuInstances.GetByID(ctx, tx, instanceID)
	if err != nil {
		return err
	}
	nodes, err := e.repos.RuInstanceNodes.ListByInstanceID(ctx, tx, instanceID)
	if err != nil {
		return err
	}
	tasks, err := e.repos.RuTasks.ListByInstanceID(ctx, tx, instanceID)
	if err != nil {
		return err
	}
	transitions, err := e.repos.RuTransitions.ListByInstanceID(ctx, tx, instanceID)
	if err != nil {
		return err
	}

	now := time.Now()
	if _, err := e.repos.HiInstances.Create(ctx, tx, model.HiInstance{
		ID:               instance.ID,
		TenantID:         instance.TenantID,
		DeploymentID:     instance.DeploymentID,
		ProcDefID:        instance.ProcDefID,
		ProcDefCode:      instance.ProcDefCode,
		ProcDefName:      instance.ProcDefName,
		ProcDefRev:       instance.ProcDefRev,
		BusinessKey:      instance.BusinessKey,
		Name:             instance.Name,
		StarterID:        instance.StarterID,
		StarterName:      instance.StarterName,
		Status:           instance.Status,
		CurrentNodeCodes: instance.CurrentNodeCodes,
		Variables:        instance.Variables,
		StartedAt:        instance.StartedAt,
		EndedAt:          instance.EndedAt,
		CreatedAt:        instance.CreatedAt,
		UpdatedAt:        instance.UpdatedAt,
		ArchivedAt:       &now,
	}); err != nil {
		return err
	}
	if err := e.repos.HiInstanceNodes.BatchCreate(ctx, tx, toHiInstanceNodes(nodes, &now)); err != nil {
		return err
	}
	if err := e.repos.HiTasks.BatchCreate(ctx, tx, toHiTasks(tasks, &now)); err != nil {
		return err
	}
	if err := e.repos.HiTransitions.BatchCreate(ctx, tx, toHiTransitions(transitions, &now)); err != nil {
		return err
	}
	if err := e.repos.RuTasks.DeleteByInstanceID(ctx, tx, instanceID); err != nil {
		return err
	}
	if err := e.repos.RuTransitions.DeleteByInstanceID(ctx, tx, instanceID); err != nil {
		return err
	}
	if err := e.repos.RuInstanceNodes.DeleteByInstanceID(ctx, tx, instanceID); err != nil {
		return err
	}
	return e.repos.RuInstances.DeleteByID(ctx, tx, instanceID)
}

func toHiInstanceNodes(items []model.RuInstanceNode, archivedAt *time.Time) []model.HiInstanceNode {
	out := make([]model.HiInstanceNode, 0, len(items))
	for _, item := range items {
		out = append(out, model.HiInstanceNode{
			ID:            item.ID,
			TenantID:      item.TenantID,
			InstanceID:    item.InstanceID,
			ProcDefID:     item.ProcDefID,
			NodeCode:      item.NodeCode,
			NodeName:      item.NodeName,
			NodeType:      item.NodeType,
			FromNodeCode:  item.FromNodeCode,
			Status:        item.Status,
			NodeVariables: item.NodeVariables,
			TokenNo:       item.TokenNo,
			BatchNo:       item.BatchNo,
			ActivatedAt:   item.ActivatedAt,
			FinishedAt:    item.FinishedAt,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
			ArchivedAt:    archivedAt,
		})
	}
	return out
}

func toHiTasks(items []model.RuTask, archivedAt *time.Time) []model.HiTask {
	out := make([]model.HiTask, 0, len(items))
	for _, item := range items {
		out = append(out, model.HiTask{
			ID:             item.ID,
			TenantID:       item.TenantID,
			InstanceID:     item.InstanceID,
			InstanceNodeID: item.InstanceNodeID,
			ProcDefID:      item.ProcDefID,
			NodeCode:       item.NodeCode,
			NodeName:       item.NodeName,
			TaskName:       item.TaskName,
			AssignmentMode: item.AssignmentMode,
			AssigneeID:     item.AssigneeID,
			AssigneeName:   item.AssigneeName,
			CandidateUsers: item.CandidateUsers,
			CandidateRoles: item.CandidateRoles,
			TaskStatus:     item.TaskStatus,
			ActionType:     item.ActionType,
			Comment:        item.Comment,
			FromNodeCode:   item.FromNodeCode,
			BatchNo:        item.BatchNo,
			IsActive:       item.IsActive,
			Rev:            item.Rev,
			ClaimedAt:      item.ClaimedAt,
			FinishedAt:     item.FinishedAt,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
			ArchivedAt:     archivedAt,
		})
	}
	return out
}

func toHiTransitions(items []model.RuTransition, archivedAt *time.Time) []model.HiTransition {
	out := make([]model.HiTransition, 0, len(items))
	for _, item := range items {
		out = append(out, model.HiTransition{
			ID:                item.ID,
			TenantID:          item.TenantID,
			InstanceID:        item.InstanceID,
			InstanceNodeID:    item.InstanceNodeID,
			TaskID:            item.TaskID,
			TransitionType:    item.TransitionType,
			FromNodeCode:      item.FromNodeCode,
			ToNodeCode:        item.ToNodeCode,
			OperatorID:        item.OperatorID,
			OperatorName:      item.OperatorName,
			Comment:           item.Comment,
			VariablesSnapshot: item.VariablesSnapshot,
			CreatedAt:         item.CreatedAt,
			ArchivedAt:        archivedAt,
		})
	}
	return out
}

func toInstance(item model.RuInstance) model.Instance {
	return model.Instance{
		ID:               item.ID,
		TenantID:         item.TenantID,
		DeploymentID:     item.DeploymentID,
		ProcDefID:        item.ProcDefID,
		ProcDefCode:      item.ProcDefCode,
		ProcDefName:      item.ProcDefName,
		ProcDefRev:       item.ProcDefRev,
		BusinessKey:      item.BusinessKey,
		Name:             item.Name,
		StarterID:        item.StarterID,
		StarterName:      item.StarterName,
		Status:           item.Status,
		CurrentNodeCodes: []string(item.CurrentNodeCodes),
		Variables:        map[string]any(item.Variables),
		StartedAt:        item.StartedAt,
		EndedAt:          item.EndedAt,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}

func toInstanceFromHi(item model.HiInstance) model.Instance {
	return model.Instance{
		ID:               item.ID,
		TenantID:         item.TenantID,
		DeploymentID:     item.DeploymentID,
		ProcDefID:        item.ProcDefID,
		ProcDefCode:      item.ProcDefCode,
		ProcDefName:      item.ProcDefName,
		ProcDefRev:       item.ProcDefRev,
		BusinessKey:      item.BusinessKey,
		Name:             item.Name,
		StarterID:        item.StarterID,
		StarterName:      item.StarterName,
		Status:           item.Status,
		CurrentNodeCodes: []string(item.CurrentNodeCodes),
		Variables:        map[string]any(item.Variables),
		StartedAt:        item.StartedAt,
		EndedAt:          item.EndedAt,
		CreatedAt:        item.CreatedAt,
		UpdatedAt:        item.UpdatedAt,
	}
}

func toInstanceNodesFromRu(items []model.RuInstanceNode) []model.InstanceNode {
	out := make([]model.InstanceNode, 0, len(items))
	for _, item := range items {
		out = append(out, model.InstanceNode{
			ID:            item.ID,
			TenantID:      item.TenantID,
			InstanceID:    item.InstanceID,
			ProcDefID:     item.ProcDefID,
			NodeCode:      item.NodeCode,
			NodeName:      item.NodeName,
			NodeType:      item.NodeType,
			FromNodeCode:  item.FromNodeCode,
			Status:        item.Status,
			NodeVariables: map[string]any(item.NodeVariables),
			TokenNo:       item.TokenNo,
			BatchNo:       item.BatchNo,
			ActivatedAt:   item.ActivatedAt,
			FinishedAt:    item.FinishedAt,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
		})
	}
	return out
}

func toInstanceNodesFromHi(items []model.HiInstanceNode) []model.InstanceNode {
	out := make([]model.InstanceNode, 0, len(items))
	for _, item := range items {
		out = append(out, model.InstanceNode{
			ID:            item.ID,
			TenantID:      item.TenantID,
			InstanceID:    item.InstanceID,
			ProcDefID:     item.ProcDefID,
			NodeCode:      item.NodeCode,
			NodeName:      item.NodeName,
			NodeType:      item.NodeType,
			FromNodeCode:  item.FromNodeCode,
			Status:        item.Status,
			NodeVariables: map[string]any(item.NodeVariables),
			TokenNo:       item.TokenNo,
			BatchNo:       item.BatchNo,
			ActivatedAt:   item.ActivatedAt,
			FinishedAt:    item.FinishedAt,
			CreatedAt:     item.CreatedAt,
			UpdatedAt:     item.UpdatedAt,
		})
	}
	return out
}

func toTasksFromRu(items []model.RuTask) []model.Task {
	out := make([]model.Task, 0, len(items))
	for _, item := range items {
		out = append(out, model.Task{
			ID:             item.ID,
			TenantID:       item.TenantID,
			InstanceID:     item.InstanceID,
			InstanceNodeID: item.InstanceNodeID,
			ProcDefID:      item.ProcDefID,
			NodeCode:       item.NodeCode,
			NodeName:       item.NodeName,
			TaskName:       item.TaskName,
			AssignmentMode: item.AssignmentMode,
			AssigneeID:     item.AssigneeID,
			AssigneeName:   item.AssigneeName,
			CandidateUsers: []string(item.CandidateUsers),
			CandidateRoles: []string(item.CandidateRoles),
			TaskStatus:     item.TaskStatus,
			ActionType:     item.ActionType,
			Comment:        item.Comment,
			FromNodeCode:   item.FromNodeCode,
			BatchNo:        item.BatchNo,
			IsActive:       item.IsActive,
			Rev:            item.Rev,
			ClaimedAt:      item.ClaimedAt,
			FinishedAt:     item.FinishedAt,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		})
	}
	return out
}

func toTasksFromHi(items []model.HiTask) []model.Task {
	out := make([]model.Task, 0, len(items))
	for _, item := range items {
		out = append(out, model.Task{
			ID:             item.ID,
			TenantID:       item.TenantID,
			InstanceID:     item.InstanceID,
			InstanceNodeID: item.InstanceNodeID,
			ProcDefID:      item.ProcDefID,
			NodeCode:       item.NodeCode,
			NodeName:       item.NodeName,
			TaskName:       item.TaskName,
			AssignmentMode: item.AssignmentMode,
			AssigneeID:     item.AssigneeID,
			AssigneeName:   item.AssigneeName,
			CandidateUsers: []string(item.CandidateUsers),
			CandidateRoles: []string(item.CandidateRoles),
			TaskStatus:     item.TaskStatus,
			ActionType:     item.ActionType,
			Comment:        item.Comment,
			FromNodeCode:   item.FromNodeCode,
			BatchNo:        item.BatchNo,
			IsActive:       item.IsActive,
			Rev:            item.Rev,
			ClaimedAt:      item.ClaimedAt,
			FinishedAt:     item.FinishedAt,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		})
	}
	return out
}

func toTransitionsFromRu(items []model.RuTransition) []model.Transition {
	out := make([]model.Transition, 0, len(items))
	for _, item := range items {
		out = append(out, model.Transition{
			ID:                item.ID,
			TenantID:          item.TenantID,
			InstanceID:        item.InstanceID,
			InstanceNodeID:    item.InstanceNodeID,
			TaskID:            item.TaskID,
			TransitionType:    item.TransitionType,
			FromNodeCode:      item.FromNodeCode,
			ToNodeCode:        item.ToNodeCode,
			OperatorID:        item.OperatorID,
			OperatorName:      item.OperatorName,
			Comment:           item.Comment,
			VariablesSnapshot: map[string]any(item.VariablesSnapshot),
			CreatedAt:         item.CreatedAt,
		})
	}
	return out
}

func toTransitionsFromHi(items []model.HiTransition) []model.Transition {
	out := make([]model.Transition, 0, len(items))
	for _, item := range items {
		out = append(out, model.Transition{
			ID:                item.ID,
			TenantID:          item.TenantID,
			InstanceID:        item.InstanceID,
			InstanceNodeID:    item.InstanceNodeID,
			TaskID:            item.TaskID,
			TransitionType:    item.TransitionType,
			FromNodeCode:      item.FromNodeCode,
			ToNodeCode:        item.ToNodeCode,
			OperatorID:        item.OperatorID,
			OperatorName:      item.OperatorName,
			Comment:           item.Comment,
			VariablesSnapshot: map[string]any(item.VariablesSnapshot),
			CreatedAt:         item.CreatedAt,
		})
	}
	return out
}
