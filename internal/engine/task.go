package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// ApproveTask 处理任务通过动作。
func (e *Engine) ApproveTask(ctx context.Context, in model.ApproveTaskInput) error {
	if in.TaskID <= 0 || in.OperatorID == "" {
		return model.ErrInvalidArgument
	}

	err := e.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		task, err := e.repos.Tasks.GetByID(ctx, tx, in.TaskID)
		if err != nil {
			return err
		}
		if task.TaskStatus != constants.TaskStatusPending {
			return model.ErrTaskNotPending
		}
		instance, err := e.repos.Instances.GetByID(ctx, tx, task.InstanceID)
		if err != nil {
			return err
		}
		instance.Variables = mergeVariables(instance.Variables, in.Variables)
		if err := e.repos.Instances.Update(ctx, tx, instance); err != nil {
			return err
		}

		now := time.Now()
		task.TaskStatus = constants.TaskStatusApproved
		task.ActionType = constants.TransitionTypeApprove
		task.Comment = in.Comment
		task.IsActive = false
		task.FinishedAt = &now
		if err := e.repos.Tasks.Update(ctx, tx, task); err != nil {
			return err
		}

		instanceNode, err := e.repos.InstanceNodes.GetByID(ctx, tx, task.InstanceNodeID)
		if err != nil {
			return err
		}
		if err := e.archiveTask(ctx, tx, task, instanceNode, instance.Variables); err != nil {
			return err
		}
		if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusDone); err != nil {
			return err
		}
		if _, err := e.repos.Transitions.Create(ctx, tx, model.Transition{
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
		task, err := e.repos.Tasks.GetByID(ctx, tx, in.TaskID)
		if err != nil {
			return err
		}
		if task.TaskStatus != constants.TaskStatusPending {
			return model.ErrTaskNotPending
		}
		instance, err := e.repos.Instances.GetByID(ctx, tx, task.InstanceID)
		if err != nil {
			return err
		}
		instance.Variables = mergeVariables(instance.Variables, in.Variables)
		if err := e.repos.Instances.Update(ctx, tx, instance); err != nil {
			return err
		}

		now := time.Now()
		task.TaskStatus = constants.TaskStatusRejected
		task.ActionType = constants.TransitionTypeReject
		task.Comment = in.Comment
		task.IsActive = false
		task.FinishedAt = &now
		if err := e.repos.Tasks.Update(ctx, tx, task); err != nil {
			return err
		}

		instanceNode, err := e.repos.InstanceNodes.GetByID(ctx, tx, task.InstanceNodeID)
		if err != nil {
			return err
		}
		if err := e.archiveTask(ctx, tx, task, instanceNode, instance.Variables); err != nil {
			return err
		}
		if err := e.completeNode(ctx, tx, instanceNode, constants.InstanceNodeStatusReject); err != nil {
			return err
		}

		g, err := e.loadGraph(ctx, tx, instance.DefVersionID)
		if err != nil {
			return err
		}
		target, ok := g.nodes[task.FromNodeCode]
		if !ok || target.NodeType != constants.NodeTypeUserTask {
			return model.ErrRejectTargetNotFound
		}

		if _, err := e.repos.Transitions.Create(ctx, tx, model.Transition{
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

		instance.CurrentNodeCodes = []string{target.NodeCode}
		if err := e.repos.Instances.Update(ctx, tx, instance); err != nil {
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

// ListTodoTasks 查询指定处理人的待办任务。
func (e *Engine) ListTodoTasks(ctx context.Context, assigneeID string) ([]model.Task, error) {
	return e.repos.Tasks.ListTodoByAssignee(ctx, e.db, assigneeID)
}

// createUserTasks 为当前用户任务节点生成待办。
func (e *Engine) createUserTasks(ctx context.Context, tx *gorm.DB, instance model.Instance, instanceNode model.InstanceNode, node model.Node) error {
	assignees, err := e.resolveAssignees(ctx, node.AssigneeType, node.AssigneeValue, instance.Variables)
	if err != nil {
		return err
	}
	if len(assignees) == 0 {
		return model.ErrUnsupportedAssignee
	}

	tasks := make([]model.Task, 0, len(assignees))
	for _, assignee := range assignees {
		tasks = append(tasks, model.Task{
			InstanceID:     instance.ID,
			InstanceNodeID: instanceNode.ID,
			DefVersionID:   instance.DefVersionID,
			NodeCode:       node.NodeCode,
			NodeName:       node.NodeName,
			TaskName:       node.NodeName,
			AssigneeID:     assignee.ID,
			AssigneeName:   assignee.Name,
			TaskStatus:     constants.TaskStatusPending,
			FromNodeCode:   instanceNode.FromNodeCode,
			BatchNo:        fmt.Sprintf("%d", time.Now().UnixNano()),
			IsActive:       true,
		})
	}
	if _, err := e.repos.Tasks.CreateBatch(ctx, tx, tasks); err != nil {
		return err
	}

	instance.CurrentNodeCodes = append(instance.CurrentNodeCodes, node.NodeCode)
	return e.repos.Instances.Update(ctx, tx, instance)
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

// archiveTask 把已处理任务写入历史表，保留任务完成时的快照。
func (e *Engine) archiveTask(ctx context.Context, tx *gorm.DB, task model.Task, node model.InstanceNode, instanceVariables map[string]any) error {
	_, err := e.repos.TaskHistories.Create(ctx, tx, model.TaskHistory{
		TaskID:                    task.ID,
		InstanceID:                task.InstanceID,
		InstanceNodeID:            task.InstanceNodeID,
		DefVersionID:              task.DefVersionID,
		NodeCode:                  task.NodeCode,
		NodeName:                  task.NodeName,
		TaskName:                  task.TaskName,
		AssigneeID:                task.AssigneeID,
		AssigneeName:              task.AssigneeName,
		TaskStatus:                task.TaskStatus,
		ActionType:                task.ActionType,
		Comment:                   task.Comment,
		FromNodeCode:              task.FromNodeCode,
		BatchNo:                   task.BatchNo,
		NodeVariablesSnapshot:     node.NodeVariables,
		InstanceVariablesSnapshot: instanceVariables,
		CreatedAt:                 task.CreatedAt,
		FinishedAt:                task.FinishedAt,
	})
	return err
}
