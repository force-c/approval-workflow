package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runAssignmentSnapshotScenario 演示快照共享模式会在节点进入时固化候选用户，后补成员看不到旧待办。
func runAssignmentSnapshotScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	starter := org.addUser("starter", "发起人")
	leader := org.addUser("leader", "组长A", "leader_role")
	late := org.addUser("late", "组长B")
	svc, _ := newTestEnv(t, org)

	defCode := "assignment_snapshot_" + suffix

	publishTestDef(t, ctx, svc, defCode, "快照共享流程",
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

	if _, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "snapshot-" + suffix,
		Name:           "快照共享审批-" + suffix,
		StarterID:      starter.ID,
	}); err != nil {
		t.Fatalf("start snapshot instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, org, "leader")
	if leaderTask.AssignmentMode != constants.AssignmentModeSnapshot {
		t.Fatalf("expected snapshot assignment mode, got %s", leaderTask.AssignmentMode)
	}
	if len(leaderTask.CandidateUsers) != 1 || leaderTask.CandidateUsers[0] != leader.ID {
		t.Fatalf("unexpected snapshot candidates: %v", leaderTask.CandidateUsers)
	}

	tasks, err := svc.ListTodoTasks(ctx, workflow.ListTodoTasksInput{
		UserID: late.ID,
		Roles:  []string{"leader_role"},
	})
	if err != nil {
		t.Fatalf("list late user tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no snapshot task for late role member, got %d", len(tasks))
	}
}

// TestAssignmentSnapshot 单独执行快照共享审批场景。
func TestAssignmentSnapshot(t *testing.T) {
	runAssignmentSnapshotScenario(t)
}

// runAssignmentDynamicScenario 演示动态共享任务需要先认领，再由认领人处理。
func runAssignmentDynamicScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	starter := org.addUser("starter", "发起人")
	late := org.addUser("late", "后来加入的组长", "leader_role")
	stranger := org.addUser("stranger", "陌生人")
	svc, _ := newTestEnv(t, org)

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
				AssigneeValue: "leader_role",
				NodeConfig:    map[string]any{"assignment_mode": constants.AssignmentModeDynamic},
			},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	if _, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "dynamic-" + suffix,
		Name:           "动态角色审批-" + suffix,
		StarterID:      starter.ID,
	}); err != nil {
		t.Fatalf("start dynamic instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, org, "late")
	if leaderTask.AssignmentMode != constants.AssignmentModeDynamic {
		t.Fatalf("expected dynamic assignment mode, got %s", leaderTask.AssignmentMode)
	}
	if len(leaderTask.CandidateRoles) != 1 || leaderTask.CandidateRoles[0] != "leader_role" {
		t.Fatalf("unexpected candidate roles: %v", leaderTask.CandidateRoles)
	}

	err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   late.ID,
		OperatorName: late.Name,
	})
	if !errors.Is(err, model.ErrTaskNotAllowed) {
		t.Fatalf("expected task not allowed before claim, got %v", err)
	}

	err = svc.ClaimTask(ctx, workflow.ClaimTaskInput{
		TaskID:        leaderTask.ID,
		OperatorID:    stranger.ID,
		OperatorName:  stranger.Name,
		OperatorRoles: stranger.Roles,
	})
	if !errors.Is(err, model.ErrTaskNotClaimable) {
		t.Fatalf("expected task not claimable, got %v", err)
	}

	if err := svc.ClaimTask(ctx, workflow.ClaimTaskInput{
		TaskID:        leaderTask.ID,
		OperatorID:    late.ID,
		OperatorName:  late.Name,
		OperatorRoles: late.Roles,
	}); err != nil {
		t.Fatalf("claim dynamic task: %v", err)
	}

	err = svc.ClaimTask(ctx, workflow.ClaimTaskInput{
		TaskID:        leaderTask.ID,
		OperatorID:    stranger.ID,
		OperatorName:  stranger.Name,
		OperatorRoles: stranger.Roles,
	})
	if !errors.Is(err, model.ErrTaskAlreadyClaimed) {
		t.Fatalf("expected task already claimed, got %v", err)
	}

	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   late.ID,
		OperatorName: late.Name,
		Comment:      "认领后处理",
	}); err != nil {
		t.Fatalf("approve dynamic task: %v", err)
	}
}

// TestAssignmentDynamic 单独执行动态角色共享审批场景。
func TestAssignmentDynamic(t *testing.T) {
	runAssignmentDynamicScenario(t)
}

// runSnapshotSharedClaimScenario 演示快照共享任务也支持认领，任一候选人处理即可。
func runSnapshotSharedClaimScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	starter := org.addUser("starter", "发起人")
	leaderA := org.addUser("leader_a", "组长A", "leader_role")
	leaderB := org.addUser("leader_b", "组长B", "leader_role")
	svc, _ := newTestEnv(t, org)

	defCode := "snapshot_shared_" + suffix

	publishTestDef(t, ctx, svc, defCode, "快照共享认领流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{
				NodeCode:      "leader",
				NodeName:      "组长共享审批",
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

	if _, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "snapshot-shared-" + suffix,
		Name:           "快照共享任务-" + suffix,
		StarterID:      starter.ID,
	}); err != nil {
		t.Fatalf("start snapshot shared instance: %v", err)
	}

	taskA := mustTodo(t, ctx, svc, org, "leader_a")
	taskB := mustTodo(t, ctx, svc, org, "leader_b")
	if taskA.ID != taskB.ID {
		t.Fatalf("expected shared snapshot task, got %d and %d", taskA.ID, taskB.ID)
	}

	if err := svc.ClaimTask(ctx, workflow.ClaimTaskInput{
		TaskID:        taskA.ID,
		OperatorID:    leaderA.ID,
		OperatorName:  leaderA.Name,
		OperatorRoles: leaderA.Roles,
	}); err != nil {
		t.Fatalf("claim snapshot shared task: %v", err)
	}

	err := svc.ClaimTask(ctx, workflow.ClaimTaskInput{
		TaskID:        taskA.ID,
		OperatorID:    leaderB.ID,
		OperatorName:  leaderB.Name,
		OperatorRoles: leaderB.Roles,
	})
	if !errors.Is(err, model.ErrTaskAlreadyClaimed) {
		t.Fatalf("expected task already claimed, got %v", err)
	}
}

// TestSnapshotSharedClaim 单独执行快照共享认领场景。
func TestSnapshotSharedClaim(t *testing.T) {
	runSnapshotSharedClaimScenario(t)
}
