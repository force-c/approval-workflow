package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runParallelGatewayScenario 演示并行审批：安全和运维都完成后，流程才会结束。
func runParallelGatewayScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	security := org.addUser("security", "安全审批人")
	ops := org.addUser("ops", "运维审批人")
	starter := org.addUser("starter", "发起人")
	svc, _ := newTestEnv(t, org)

	defCode := "resource_parallel_" + suffix

	publishTestDef(t, ctx, svc, defCode, "资源开通并行流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "split", NodeName: "并行分叉", NodeType: constants.NodeTypeParallelGateway, GatewayMode: constants.GatewayModeSplit, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "security", NodeName: "安全审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: security.ID},
			{NodeCode: "ops", NodeName: "运维审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: ops.ID},
			{NodeCode: "join", NodeName: "并行汇聚", NodeType: constants.NodeTypeParallelGateway, GatewayMode: constants.GatewayModeJoin, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "split", EdgeType: "normal"},
			{FromNodeCode: "split", ToNodeCode: "security", EdgeType: "normal"},
			{FromNodeCode: "split", ToNodeCode: "ops", EdgeType: "normal"},
			{FromNodeCode: "security", ToNodeCode: "join", EdgeType: "normal"},
			{FromNodeCode: "ops", ToNodeCode: "join", EdgeType: "normal"},
			{FromNodeCode: "join", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "resource-" + suffix,
		Name:           "生产环境资源开通-" + suffix,
		StarterID:      starter.ID,
		Variables: map[string]any{
			"resource_type": "prod-env",
		},
	})
	if err != nil {
		t.Fatalf("start parallel instance: %v", err)
	}

	securityTask := mustTodo(t, ctx, svc, org, "security")
	opsTask := mustTodo(t, ctx, svc, org, "ops")

	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: securityTask.ID, OperatorID: security.ID}); err != nil {
		t.Fatalf("approve security task: %v", err)
	}

	midDetail, err := svc.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get middle instance detail: %v", err)
	}
	if midDetail.Instance.Status != constants.InstanceStatusRunning {
		t.Fatalf("expected running instance after one branch, got %s", midDetail.Instance.Status)
	}

	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{TaskID: opsTask.ID, OperatorID: ops.ID}); err != nil {
		t.Fatalf("approve ops task: %v", err)
	}

	finalDetail, err := svc.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get final instance detail: %v", err)
	}
	if finalDetail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected completed instance, got %s", finalDetail.Instance.Status)
	}
}

// TestParallel 单独执行并行网关场景。
func TestParallel(t *testing.T) {
	runParallelGatewayScenario(t)
}
