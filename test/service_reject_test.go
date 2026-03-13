package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runRejectResubmitScenario 演示权限申请被老板驳回后，申请人修改并重新提交，流程直接回到老板审批。
func runRejectResubmitScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	applicant := org.addUser("applicant", "申请人")
	leader := org.addUser("leader", "组长")
	manager := org.addUser("manager", "主管")
	boss := org.addUser("boss", "老板")
	svc, _ := newTestEnv(t, org)

	defCode := "permission_resubmit_" + suffix

	publishTestDef(t, ctx, svc, defCode, "权限申请驳回重提流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "组长审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
			{NodeCode: "manager", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$manager_id"},
			{NodeCode: "rework", NodeName: "申请人修改并提交老板审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$applicant_id"},
			{NodeCode: "boss", NodeName: "老板审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$boss_id"},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "manager", EdgeType: "normal"},
			{FromNodeCode: "manager", ToNodeCode: "rework", EdgeType: "normal"},
			{FromNodeCode: "rework", ToNodeCode: "boss", EdgeType: "normal"},
			{FromNodeCode: "boss", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "permission-" + suffix,
		Name:           "生产权限申请-" + suffix,
		StarterID:      applicant.ID,
		StarterName:    applicant.Name,
		Variables: map[string]any{
			"applicant_id": applicant.ID,
			"leader_id":    leader.ID,
			"manager_id":   manager.ID,
			"boss_id":      boss.ID,
			"resource":     "prod-console",
		},
	})
	if err != nil {
		t.Fatalf("start permission instance: %v", err)
	}

	leaderTask := mustTodo(t, ctx, svc, org, "leader")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       leaderTask.ID,
		OperatorID:   leader.ID,
		OperatorName: "组长",
		Comment:      "组长同意",
	}); err != nil {
		t.Fatalf("approve leader task: %v", err)
	}

	managerTask := mustTodo(t, ctx, svc, org, "manager")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       managerTask.ID,
		OperatorID:   manager.ID,
		OperatorName: "主管",
		Comment:      "主管同意",
	}); err != nil {
		t.Fatalf("approve manager task: %v", err)
	}

	firstSubmit := mustTodo(t, ctx, svc, org, "applicant")
	if firstSubmit.NodeCode != "rework" {
		t.Fatalf("expected rework node, got %s", firstSubmit.NodeCode)
	}
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       firstSubmit.ID,
		OperatorID:   applicant.ID,
		OperatorName: "申请人",
		Comment:      "材料已补充，提交老板审批",
	}); err != nil {
		t.Fatalf("submit to boss first time: %v", err)
	}

	bossTask := mustTodo(t, ctx, svc, org, "boss")
	if bossTask.FromNodeCode != "rework" {
		t.Fatalf("expected boss task from rework, got %s", bossTask.FromNodeCode)
	}
	if err := svc.RejectTask(ctx, workflow.RejectTaskInput{
		TaskID:       bossTask.ID,
		OperatorID:   boss.ID,
		OperatorName: "老板",
		Comment:      "权限范围过大，请重新调整",
		Variables: map[string]any{
			"resource": "prod-console-readonly",
		},
	}); err != nil {
		t.Fatalf("reject boss task: %v", err)
	}

	mustNoTodo(t, ctx, svc, org, "leader")
	mustNoTodo(t, ctx, svc, org, "manager")

	resubmit := mustTodo(t, ctx, svc, org, "applicant")
	if resubmit.NodeCode != "rework" {
		t.Fatalf("expected rework task after reject, got %s", resubmit.NodeCode)
	}
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       resubmit.ID,
		OperatorID:   applicant.ID,
		OperatorName: "申请人",
		Comment:      "已按要求缩小权限，重新提交",
	}); err != nil {
		t.Fatalf("resubmit to boss: %v", err)
	}

	secondBoss := mustTodo(t, ctx, svc, org, "boss")
	if secondBoss.FromNodeCode != "rework" {
		t.Fatalf("expected second boss task from rework, got %s", secondBoss.FromNodeCode)
	}
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       secondBoss.ID,
		OperatorID:   boss.ID,
		OperatorName: "老板",
		Comment:      "同意开通只读权限",
	}); err != nil {
		t.Fatalf("approve second boss task: %v", err)
	}

	detail, err := svc.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get permission instance detail: %v", err)
	}
	if detail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected completed instance, got %s", detail.Instance.Status)
	}
	if detail.Instance.Variables["resource"] != "prod-console-readonly" {
		t.Fatalf("expected updated resource variable, got %v", detail.Instance.Variables["resource"])
	}
}

// TestRejectResubmit 单独执行驳回重提场景。
func TestRejectResubmit(t *testing.T) {
	runRejectResubmitScenario(t)
}
