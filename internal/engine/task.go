package engine

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// ClaimTask 认领共享待办。
func (e *Engine) ClaimTask(ctx context.Context, in model.ClaimTaskInput) error {
	if in.TaskID <= 0 || in.OperatorID == "" {
		return model.ErrInvalidArgument
	}

	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, err := e.repos.RuTasks.GetByID(ctx, tx, in.TaskID)
		if err != nil {
			return err
		}
		if task.TaskStatus != constants.TaskStatusPending || !task.IsActive {
			return model.ErrTaskNotPending
		}
		if task.AssigneeID != "" {
			if task.AssigneeID == in.OperatorID {
				return nil
			}
			return model.ErrTaskAlreadyClaimed
		}
		if !canClaimTask(task, in.OperatorID, in.OperatorRoles) {
			return model.ErrTaskNotClaimable
		}

		now := time.Now()
		ok, err := e.repos.RuTasks.Claim(ctx, tx, task.ID, in.OperatorID, in.OperatorName, &now)
		if err != nil {
			return err
		}
		if !ok {
			return model.ErrTaskAlreadyClaimed
		}
		return nil
	})
	if err != nil {
		return err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.task.claimed", "task_id", in.TaskID, "operator_id", in.OperatorID)
	}
	return nil
}

// ApproveTask 处理任务通过动作。
func (e *Engine) ApproveTask(ctx context.Context, in model.ApproveTaskInput) error {
	if in.TaskID <= 0 || in.OperatorID == "" {
		return model.ErrInvalidArgument
	}

	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, err := e.repos.RuTasks.GetByID(ctx, tx, in.TaskID)
		if err != nil {
			return err
		}
		if task.TaskStatus != constants.TaskStatusPending {
			return model.ErrTaskNotPending
		}
		if !canOperateTask(task, in.OperatorID) {
			return model.ErrTaskNotAllowed
		}
		instance, err := e.repos.RuInstances.GetByID(ctx, tx, task.InstanceID)
		if err != nil {
			return err
		}
		instance.Variables = mergeVariables(instance.Variables, in.Variables)
		if err := e.repos.RuInstances.Update(ctx, tx, instance); err != nil {
			return err
		}

		now := time.Now()
		ok, err := e.repos.RuTasks.Complete(ctx, tx, task.ID, in.OperatorID, constants.TaskStatusApproved, constants.TransitionTypeApprove, in.Comment, &now)
		if err != nil {
			return err
		}
		if !ok {
			return model.ErrTaskNotPending
		}
		task.TaskStatus = constants.TaskStatusApproved
		task.ActionType = constants.TransitionTypeApprove
		task.Comment = in.Comment
		task.IsActive = false
		task.FinishedAt = &now

		instanceNode, err := e.repos.RuInstanceNodes.GetByID(ctx, tx, task.InstanceNodeID)
		if err != nil {
			return err
		}
		if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
			return err
		}
		if _, err := e.repos.RuTransitions.Create(ctx, tx, model.RuTransition{
			TenantID:          task.TenantID,
			InstanceID:        task.InstanceID,
			InstanceNodeID:    task.InstanceNodeID,
			TaskID:            task.ID,
			TransitionType:    constants.TransitionTypeApprove,
			FromNodeCode:      task.NodeCode,
			OperatorID:        in.OperatorID,
			OperatorName:      in.OperatorName,
			Comment:           in.Comment,
			VariablesSnapshot: instance.Variables,
		}); err != nil {
			return err
		}

		return e.forwardByEdges(ctx, tx, instance, instanceNode, task.NodeCode, task.NodeCode)
	})
	if err != nil {
		return err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.task.approved", "task_id", in.TaskID)
	}
	return nil
}

// RejectTask 按直接上游审批节点执行普通驳回。
func (e *Engine) RejectTask(ctx context.Context, in model.RejectTaskInput) error {
	if in.TaskID <= 0 || in.OperatorID == "" {
		return model.ErrInvalidArgument
	}

	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, err := e.repos.RuTasks.GetByID(ctx, tx, in.TaskID)
		if err != nil {
			return err
		}
		if task.TaskStatus != constants.TaskStatusPending {
			return model.ErrTaskNotPending
		}
		if !canOperateTask(task, in.OperatorID) {
			return model.ErrTaskNotAllowed
		}
		instance, err := e.repos.RuInstances.GetByID(ctx, tx, task.InstanceID)
		if err != nil {
			return err
		}
		instance.Variables = mergeVariables(instance.Variables, in.Variables)
		if err := e.repos.RuInstances.Update(ctx, tx, instance); err != nil {
			return err
		}

		now := time.Now()
		ok, err := e.repos.RuTasks.Complete(ctx, tx, task.ID, in.OperatorID, constants.TaskStatusRejected, constants.TransitionTypeReject, in.Comment, &now)
		if err != nil {
			return err
		}
		if !ok {
			return model.ErrTaskNotPending
		}
		task.TaskStatus = constants.TaskStatusRejected
		task.ActionType = constants.TransitionTypeReject
		task.Comment = in.Comment
		task.IsActive = false
		task.FinishedAt = &now

		instanceNode, err := e.repos.RuInstanceNodes.GetByID(ctx, tx, task.InstanceNodeID)
		if err != nil {
			return err
		}
		if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusReject); err != nil {
			return err
		}

		g, err := e.loadGraph(ctx, tx, instance.ProcDefID)
		if err != nil {
			return err
		}
		target, ok := g.nodes[task.FromNodeCode]
		if !ok || target.NodeType != constants.NodeTypeUserTask {
			return model.ErrRejectTargetNotFound
		}

		if _, err := e.repos.RuTransitions.Create(ctx, tx, model.RuTransition{
			TenantID:          task.TenantID,
			InstanceID:        task.InstanceID,
			InstanceNodeID:    task.InstanceNodeID,
			TaskID:            task.ID,
			TransitionType:    constants.TransitionTypeReject,
			FromNodeCode:      task.NodeCode,
			ToNodeCode:        target.NodeCode,
			OperatorID:        in.OperatorID,
			OperatorName:      in.OperatorName,
			Comment:           in.Comment,
			VariablesSnapshot: instance.Variables,
		}); err != nil {
			return err
		}

		instance.CurrentNodeCodes = model.JSONStrings{target.NodeCode}
		if err := e.repos.RuInstances.Update(ctx, tx, instance); err != nil {
			return err
		}
		return e.activateNode(ctx, tx, instance, target, task.NodeCode, map[string]any{}, in.OperatorID, in.OperatorName, in.Comment, constants.TransitionTypeReject, task.ID)
	})
	if err != nil {
		return err
	}

	if e.logger != nil {
		e.logger.Infow(ctx, "workflow.task.rejected", "task_id", in.TaskID)
	}
	return nil
}

// ListTodoTasks 查询指定用户及其角色下可见的待办任务。
func (e *Engine) ListTodoTasks(ctx context.Context, in model.ListTodoTasksInput) ([]model.Task, error) {
	tasks, err := e.repos.RuTasks.ListPendingByUserOrDynamic(ctx, e.db, in.UserID)
	if err != nil {
		return nil, err
	}
	return toTasksFromRu(filterTodoTasks(tasks, in.UserID, in.Roles)), nil
}

// createUserTasks 为当前用户任务节点生成待办。
func (e *Engine) createUserTasks(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	assignmentMode := getAssignmentMode(node)
	if assignmentMode == constants.AssignmentModeDynamic {
		return e.createDynamicRoleTask(ctx, tx, instance, instanceNode, node)
	}

	assignees, err := e.resolveAssignees(ctx, node.AssigneeType, node.AssigneeValue, map[string]any(instance.Variables))
	if err != nil {
		return err
	}
	if len(assignees) == 0 {
		return model.ErrUnsupportedAssignee
	}

	shareByCandidates := node.AssigneeType == constants.AssigneeTypeRoleID || len(assignees) > 1
	if !shareByCandidates && len(assignees) == 1 {
		assignee := assignees[0]
		_, err = e.repos.RuTasks.CreateBatch(ctx, tx, []model.RuTask{{
			TenantID:       instance.TenantID,
			InstanceID:     instance.ID,
			InstanceNodeID: instanceNode.ID,
			ProcDefID:      instance.ProcDefID,
			NodeCode:       node.NodeCode,
			NodeName:       node.NodeName,
			TaskName:       node.NodeName,
			AssignmentMode: constants.AssignmentModeSnapshot,
			AssigneeID:     assignee.ID,
			AssigneeName:   assignee.Name,
			TaskStatus:     constants.TaskStatusPending,
			FromNodeCode:   instanceNode.FromNodeCode,
			BatchNo:        fmt.Sprintf("%d", time.Now().UnixNano()),
			IsActive:       true,
		}})
		if err != nil {
			return err
		}
	} else {
		candidateUsers := make([]string, 0, len(assignees))
		for _, assignee := range assignees {
			candidateUsers = append(candidateUsers, assignee.ID)
		}
		_, err = e.repos.RuTasks.CreateBatch(ctx, tx, []model.RuTask{{
			TenantID:       instance.TenantID,
			InstanceID:     instance.ID,
			InstanceNodeID: instanceNode.ID,
			ProcDefID:      instance.ProcDefID,
			NodeCode:       node.NodeCode,
			NodeName:       node.NodeName,
			TaskName:       node.NodeName,
			AssignmentMode: constants.AssignmentModeSnapshot,
			CandidateUsers: model.JSONStrings(candidateUsers),
			TaskStatus:     constants.TaskStatusPending,
			FromNodeCode:   instanceNode.FromNodeCode,
			BatchNo:        fmt.Sprintf("%d", time.Now().UnixNano()),
			IsActive:       true,
		}})
		if err != nil {
			return err
		}
	}

	if err != nil {
		return err
	}

	instance.CurrentNodeCodes = append(instance.CurrentNodeCodes, node.NodeCode)
	return e.repos.RuInstances.Update(ctx, tx, instance)
}

// createDynamicRoleTask 为动态候选角色节点创建共享待办。
func (e *Engine) createDynamicRoleTask(ctx context.Context, tx *gorm.DB, instance model.RuInstance, instanceNode model.RuInstanceNode, node model.Node) error {
	roleKeys, err := e.resolveCandidateRoles(node.AssigneeType, node.AssigneeValue, map[string]any(instance.Variables))
	if err != nil {
		return err
	}
	if len(roleKeys) == 0 {
		return model.ErrUnsupportedAssignee
	}

	_, err = e.repos.RuTasks.CreateBatch(ctx, tx, []model.RuTask{{
		TenantID:       instance.TenantID,
		InstanceID:     instance.ID,
		InstanceNodeID: instanceNode.ID,
		ProcDefID:      instance.ProcDefID,
		NodeCode:       node.NodeCode,
		NodeName:       node.NodeName,
		TaskName:       node.NodeName,
		AssignmentMode: constants.AssignmentModeDynamic,
		CandidateRoles: model.JSONStrings(roleKeys),
		TaskStatus:     constants.TaskStatusPending,
		FromNodeCode:   instanceNode.FromNodeCode,
		BatchNo:        fmt.Sprintf("%d", time.Now().UnixNano()),
		IsActive:       true,
	}})
	if err != nil {
		return err
	}

	instance.CurrentNodeCodes = append(instance.CurrentNodeCodes, node.NodeCode)
	return e.repos.RuInstances.Update(ctx, tx, instance)
}

// resolveAssignees 先走外部解析器，未提供时再使用内置最小解析规则。
func (e *Engine) resolveAssignees(ctx context.Context, assigneeType string, assigneeValue string, variables map[string]any) ([]Assignee, error) {
	if e.resolver != nil {
		return e.resolver.Resolve(ctx, assigneeType, assigneeValue, variables)
	}

	switch assigneeType {
	case constants.AssigneeTypeUserID:
		return []Assignee{{ID: assigneeValue}}, nil
	case constants.AssigneeTypeVariable:
		value, ok := variables[trimVariablePrefix(assigneeValue)]
		if !ok {
			return nil, nil
		}
		switch v := value.(type) {
		case string:
			return []Assignee{{ID: v}}, nil
		case []string:
			out := make([]Assignee, 0, len(v))
			for _, item := range v {
				out = append(out, Assignee{ID: item})
			}
			return out, nil
		case []any:
			out := make([]Assignee, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					out = append(out, Assignee{ID: s})
				}
			}
			return out, nil
		default:
			return nil, model.ErrUnsupportedAssignee
		}
	default:
		return nil, model.ErrUnsupportedAssignee
	}
}

// resolveCandidateRoles 解析动态候选任务的角色标识集合。
func (e *Engine) resolveCandidateRoles(assigneeType string, assigneeValue string, variables map[string]any) ([]string, error) {
	switch assigneeType {
	case constants.AssigneeTypeRoleID:
		return splitValues(assigneeValue), nil
	case constants.AssigneeTypeVariable:
		value, ok := variables[trimVariablePrefix(assigneeValue)]
		if !ok {
			return nil, nil
		}
		return valuesToStrings(value)
	default:
		return nil, model.ErrUnsupportedAssignee
	}
}

// getAssignmentMode 从节点配置中提取分配模式，默认使用快照模式。
func getAssignmentMode(node model.Node) string {
	if raw, ok := map[string]any(node.NodeConfig)["assignment_mode"]; ok {
		if value, ok := raw.(string); ok && value == constants.AssignmentModeDynamic {
			return constants.AssignmentModeDynamic
		}
	}
	return constants.AssignmentModeSnapshot
}

// canOperateTask 校验操作者是否具备任务处理权限。
func canOperateTask(task model.RuTask, operatorID string) bool {
	return task.AssigneeID != "" && task.AssigneeID == operatorID
}

// filterTodoTasks 在应用层过滤动态候选角色任务，兼容不同数据库方言。
func filterTodoTasks(tasks []model.RuTask, userID string, roleKeys []string) []model.RuTask {
	out := make([]model.RuTask, 0, len(tasks))
	for _, task := range tasks {
		switch {
		case task.AssigneeID == userID:
			out = append(out, task)
		case len(task.CandidateUsers) > 0:
			if hasOverlap([]string(task.CandidateUsers), []string{userID}) {
				out = append(out, task)
			}
		case len(task.CandidateRoles) > 0:
			if hasOverlap([]string(task.CandidateRoles), roleKeys) {
				out = append(out, task)
			}
		}
	}
	return out
}

// canClaimTask 校验共享任务是否允许当前用户认领。
func canClaimTask(task model.RuTask, operatorID string, operatorRoles []string) bool {
	if task.AssigneeID != "" {
		return false
	}
	if len(task.CandidateUsers) > 0 {
		return hasOverlap([]string(task.CandidateUsers), []string{operatorID})
	}
	if len(task.CandidateRoles) > 0 {
		return hasOverlap([]string(task.CandidateRoles), operatorRoles)
	}
	return false
}

// hasOverlap 判断两个字符串集合是否存在交集。
func hasOverlap(left []string, right []string) bool {
	if len(left) == 0 || len(right) == 0 {
		return false
	}
	set := make(map[string]struct{}, len(right))
	for _, item := range right {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		set[item] = struct{}{}
	}
	for _, item := range left {
		if _, ok := set[strings.TrimSpace(item)]; ok {
			return true
		}
	}
	return false
}

// splitValues 把逗号分隔的角色配置拆成字符串切片。
func splitValues(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		out = append(out, part)
	}
	return out
}

// valuesToStrings 把变量值转换成字符串切片。
func valuesToStrings(value any) ([]string, error) {
	switch v := value.(type) {
	case string:
		return splitValues(v), nil
	case []string:
		out := make([]string, 0, len(v))
		for _, item := range v {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			out = append(out, item)
		}
		return out, nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			text, ok := item.(string)
			if !ok {
				return nil, model.ErrUnsupportedAssignee
			}
			text = strings.TrimSpace(text)
			if text == "" {
				continue
			}
			out = append(out, text)
		}
		return out, nil
	default:
		return nil, model.ErrUnsupportedAssignee
	}
}
