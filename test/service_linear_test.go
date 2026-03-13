package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runLinearScenario 演示简单线性审批：主管审批后由财务确认，最后结束。
func runLinearScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	leader := org.addUser("leader", "直属主管")
	finance := org.addUser("finance", "财务")
	applicant := org.addUser("applicant", "张三")
	svc, _ := newTestEnv(t, org)

	defCode := "leave_linear_" + suffix

	publishTestDef(t, ctx, svc, defCode, "请假线性流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
			{NodeCode: "finance", NodeName: "财务确认", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: finance.ID},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "finance", EdgeType: "normal"},
			{FromNodeCode: "finance", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "leave-" + suffix,
		Name:           "张三请假单-" + suffix,
		StarterID:      applicant.ID,
		StarterName:    applicant.Name,
		Variables: map[string]any{
			"leader_id": leader.ID,
			"days":      2,
		},
	})
	if err != nil {
		t.Fatalf("start instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, org, "leader")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   leader.ID,
		OperatorName: "直属主管",
		Comment:      "同意请假",
	}); err != nil {
		t.Fatalf("approve leader task: %v", err)
	}

	financeTask := mustTodo(t, ctx, svc, org, "finance")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       financeTask.ID,
		OperatorID:   finance.ID,
		OperatorName: "财务",
		Comment:      "已登记",
	}); err != nil {
		t.Fatalf("approve finance task: %v", err)
	}

	detail, err := svc.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get instance detail: %v", err)
	}
	if detail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected completed instance, got %s", detail.Instance.Status)
	}
	if len(detail.Instance.CurrentNodeCodes) != 0 {
		t.Fatalf("expected no current nodes, got %v", detail.Instance.CurrentNodeCodes)
	}
}

// TestLinear 单独执行线性审批场景。
func TestLinear(t *testing.T) {
	runLinearScenario(t)
}
