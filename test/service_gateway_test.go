package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runExclusiveGatewayScenario 演示排他网关：请假天数小于 3 天直接结束，否则走老板审批。
func runExclusiveGatewayScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	shortLeader := org.addUser("short_leader", "短假主管")
	longLeader := org.addUser("long_leader", "长假主管")
	boss := org.addUser("boss", "老板")
	shortStarter := org.addUser("short_starter", "李四")
	longStarter := org.addUser("long_starter", "王五")
	svc, _ := newTestEnv(t, org)

	defCode := "leave_gateway_" + suffix

	publishTestDef(t, ctx, svc, defCode, "请假网关流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
			{NodeCode: "days_gate", NodeName: "天数判断", NodeType: constants.NodeTypeExclusiveGateway, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "boss", NodeName: "老板审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: boss.ID},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "days_gate", EdgeType: "normal"},
			{FromNodeCode: "days_gate", ToNodeCode: "end", EdgeType: "condition", ConditionExpr: "$days < 3", Priority: 1},
			{FromNodeCode: "days_gate", ToNodeCode: "boss", EdgeType: "condition", ConditionExpr: "$days >= 3", Priority: 2},
			{FromNodeCode: "boss", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	shortInstance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "leave-short-" + suffix,
		Name:           "短假单-" + suffix,
		StarterID:      shortStarter.ID,
		Variables: map[string]any{
			"leader_id": shortLeader.ID,
			"days":      2,
		},
	})
	if err != nil {
		t.Fatalf("start short instance: %v", err)
	}

	shortLeaderTask := mustTodo(t, ctx, svc, org, "short_leader")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: shortLeaderTask.ID, OperatorID: shortLeader.ID}); err != nil {
		t.Fatalf("approve short leader task: %v", err)
	}
	mustNoTodo(t, ctx, svc, org, "boss")

	shortDetail, err := svc.GetInstanceDetail(ctx, shortInstance.ID)
	if err != nil {
		t.Fatalf("get short instance detail: %v", err)
	}
	if shortDetail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected short instance completed, got %s", shortDetail.Instance.Status)
	}

	longInstance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "leave-long-" + suffix,
		Name:           "长假单-" + suffix,
		StarterID:      longStarter.ID,
		Variables: map[string]any{
			"leader_id": longLeader.ID,
			"days":      5,
		},
	})
	if err != nil {
		t.Fatalf("start long instance: %v", err)
	}

	longLeaderTask := mustTodo(t, ctx, svc, org, "long_leader")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: longLeaderTask.ID, OperatorID: longLeader.ID}); err != nil {
		t.Fatalf("approve long leader task: %v", err)
	}

	bossTask := mustTodo(t, ctx, svc, org, "boss")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: bossTask.ID, OperatorID: boss.ID}); err != nil {
		t.Fatalf("approve boss task: %v", err)
	}

	longDetail, err := svc.GetInstanceDetail(ctx, longInstance.ID)
	if err != nil {
		t.Fatalf("get long instance detail: %v", err)
	}
	if longDetail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected long instance completed, got %s", longDetail.Instance.Status)
	}
}

// TestGateway 单独执行排他网关场景。
func TestGateway(t *testing.T) {
	runExclusiveGatewayScenario(t)
}
