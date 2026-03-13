package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// TestLinear 演示简单线性审批：主管审批后由财务确认，最后结束。
func TestLinear(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestEnv(t)
	suffix := uniqueSuffix(t)

	leaderID := "leader_" + suffix
	financeID := "finance_" + suffix
	defCode := "leave_linear_" + suffix

	publishTestDef(t, ctx, svc, defCode, "请假线性流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
			{NodeCode: "finance", NodeName: "财务确认", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: financeID},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "finance", EdgeType: "normal"},
			{FromNodeCode: "finance", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DefCode:     defCode,
		BusinessKey: "leave-" + suffix,
		Title:       "张三请假单-" + suffix,
		StarterID:   "zhangsan_" + suffix,
		StarterName: "张三",
		Variables: map[string]any{
			"leader_id": leaderID,
			"days":      2,
		},
	})
	if err != nil {
		t.Fatalf("start instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, leaderID)
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   leaderID,
		OperatorName: "直属主管",
		Comment:      "同意请假",
	}); err != nil {
		t.Fatalf("approve leader task: %v", err)
	}

	financeTask := mustTodo(t, ctx, svc, financeID)
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       financeTask.ID,
		OperatorID:   financeID,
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
