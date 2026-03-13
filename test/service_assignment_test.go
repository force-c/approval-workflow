package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// TestAssignmentSnapshot 演示快照模式会在节点进入时固化实际审批人。
func TestAssignmentSnapshot(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestEnv(t)
	suffix := uniqueSuffix(t)

	leaderID := "leader_" + suffix
	lateUserID := "late_" + suffix
	defCode := "assignment_snapshot_" + suffix

	publishTestDef(t, ctx, svc, defCode, "快照分配流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{
				NodeCode:      "leader",
				NodeName:      "组长审批",
				NodeType:      constants.NodeTypeUserTask,
				GatewayMode:   constants.GatewayModeNone,
				AssigneeType:  constants.AssigneeTypeRoleID,
				AssigneeValue: "leader_role",
				NodeConfig:    map[string]any{"assignment_mode": constants.AssignmentModeSnapshot},
			},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	_, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DefCode:     defCode,
		BusinessKey: "snapshot-" + suffix,
		Title:       "快照审批-" + suffix,
		StarterID:   "starter_" + suffix,
		Variables: map[string]any{
			"role_leader_role": leaderID,
		},
	})
	if err != nil {
		t.Fatalf("start snapshot instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, leaderID)
	if leaderTask.AssignmentMode != constants.AssignmentModeSnapshot {
		t.Fatalf("expected snapshot assignment mode, got %s", leaderTask.AssignmentMode)
	}

	tasks, err := svc.ListTodoTasks(ctx, workflow.ListTodoTasksInput{
		UserID: lateUserID,
		Roles:  []string{"leader_role"},
	})
	if err != nil {
		t.Fatalf("list late user tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no snapshot task for late role member, got %d", len(tasks))
	}
}

// TestAssignmentDynamic 演示动态角色模式按当前角色集合匹配待办，并校验处理权限。
func TestAssignmentDynamic(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestEnv(t)
	suffix := uniqueSuffix(t)

	leaderRole := "leader_role_" + suffix
	lateUserID := "late_" + suffix
	strangerID := "stranger_" + suffix
	defCode := "assignment_dynamic_" + suffix

	publishTestDef(t, ctx, svc, defCode, "动态角色审批流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{
				NodeCode:      "leader",
				NodeName:      "组长审批",
				NodeType:      constants.NodeTypeUserTask,
				GatewayMode:   constants.GatewayModeNone,
				AssigneeType:  constants.AssigneeTypeRoleID,
				AssigneeValue: leaderRole,
				NodeConfig:    map[string]any{"assignment_mode": constants.AssignmentModeDynamic},
			},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	_, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DefCode:     defCode,
		BusinessKey: "dynamic-" + suffix,
		Title:       "动态角色审批-" + suffix,
		StarterID:   "starter_" + suffix,
	})
	if err != nil {
		t.Fatalf("start dynamic instance: %v", err)
	}

	mustNoTodo(t, ctx, svc, lateUserID)
	leaderTask := mustRoleTodo(t, ctx, svc, lateUserID, leaderRole)
	if leaderTask.AssignmentMode != constants.AssignmentModeDynamic {
		t.Fatalf("expected dynamic assignment mode, got %s", leaderTask.AssignmentMode)
	}
	if len(leaderTask.CandidateRoles) != 1 || leaderTask.CandidateRoles[0] != leaderRole {
		t.Fatalf("unexpected candidate roles: %v", leaderTask.CandidateRoles)
	}

	err = svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   strangerID,
		OperatorName: "陌生人",
	})
	if !errors.Is(err, model.ErrTaskNotAllowed) {
		t.Fatalf("expected task not allowed, got %v", err)
	}

	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:        leaderTask.ID,
		OperatorID:    lateUserID,
		OperatorName:  "后来加入的组长",
		OperatorRoles: []string{leaderRole},
		Comment:       "按当前角色接手审批",
	}); err != nil {
		t.Fatalf("approve dynamic task: %v", err)
	}
}
