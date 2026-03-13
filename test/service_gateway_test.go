package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// TestGateway 演示排他网关：请假天数小于 3 天直接结束，否则走老板审批。
func TestGateway(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestEnv(t)
	suffix := uniqueSuffix(t)

	shortLeaderID := "leader_short_" + suffix
	longLeaderID := "leader_long_" + suffix
	bossID := "boss_" + suffix
	defCode := "leave_gateway_" + suffix

	publishTestDef(t, ctx, svc, defCode, "请假网关流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
			{NodeCode: "days_gate", NodeName: "天数判断", NodeType: constants.NodeTypeExclusiveGateway, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "boss", NodeName: "老板审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: bossID},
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
		DefCode:     defCode,
		BusinessKey: "leave-short-" + suffix,
		Title:       "短假单-" + suffix,
		StarterID:   "lisi_" + suffix,
		Variables: map[string]any{
			"leader_id": shortLeaderID,
			"days":      2,
		},
	})
	if err != nil {
		t.Fatalf("start short instance: %v", err)
	}

	shortLeaderTask := mustTodo(t, ctx, svc, shortLeaderID)
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: shortLeaderTask.ID, OperatorID: shortLeaderID}); err != nil {
		t.Fatalf("approve short leader task: %v", err)
	}
	mustNoTodo(t, ctx, svc, bossID)

	shortDetail, err := svc.GetInstanceDetail(ctx, shortInstance.ID)
	if err != nil {
		t.Fatalf("get short instance detail: %v", err)
	}
	if shortDetail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected short instance completed, got %s", shortDetail.Instance.Status)
	}

	longInstance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DefCode:     defCode,
		BusinessKey: "leave-long-" + suffix,
		Title:       "长假单-" + suffix,
		StarterID:   "wangwu_" + suffix,
		Variables: map[string]any{
			"leader_id": longLeaderID,
			"days":      5,
		},
	})
	if err != nil {
		t.Fatalf("start long instance: %v", err)
	}

	longLeaderTask := mustTodo(t, ctx, svc, longLeaderID)
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: longLeaderTask.ID, OperatorID: longLeaderID}); err != nil {
		t.Fatalf("approve long leader task: %v", err)
	}

	bossTask := mustTodo(t, ctx, svc, bossID)
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: bossTask.ID, OperatorID: bossID}); err != nil {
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
