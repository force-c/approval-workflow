package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runDefaultTenantScenario 验证默认租户兜底与缺失租户时的错误行为。
func runDefaultTenantScenario(t *testing.T) {
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	starter := org.addUser("starter", "发起人")
	leader := org.addUser("leader", "组长")
	_, db := newTestEnv(t, org)

	svcWithDefault, err := workflow.New(
		workflow.WithDB(db),
		workflow.WithAssigneeResolver(testResolver{org: org}),
		workflow.WithDefaultTenant("tenant_default_"+suffix),
	)
	if err != nil {
		t.Fatalf("new service with default tenant: %v", err)
	}

	svcWithoutDefault, err := workflow.New(
		workflow.WithDB(db),
		workflow.WithAssigneeResolver(testResolver{org: org}),
	)
	if err != nil {
		t.Fatalf("new service without default tenant: %v", err)
	}

	if _, err := svcWithoutDefault.CreateDef(context.Background(), workflow.CreateDefInput{
		Code:      "missing_tenant_" + suffix,
		Name:      "缺少租户",
		CreatedBy: "tester",
	}); !errors.Is(err, model.ErrTenantRequired) {
		t.Fatalf("expected tenant required without default tenant, got %v", err)
	}

	ctx := context.Background()
	code := "default_tenant_" + suffix

	publishTestDef(t, ctx, svcWithDefault, code, "默认租户流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "leader", NodeName: "组长审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: leader.ID},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
			{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svcWithDefault.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: code,
		BusinessKey:    "default-tenant-" + suffix,
		Name:           "默认租户实例",
		StarterID:      starter.ID,
		StarterName:    starter.Name,
	})
	if err != nil {
		t.Fatalf("start instance with default tenant: %v", err)
	}
	if instance.TenantID != "tenant_default_"+suffix {
		t.Fatalf("expected default tenant id, got %s", instance.TenantID)
	}

	todo := mustTodo(t, ctx, svcWithDefault, org, "leader")
	if todo.TenantID != "tenant_default_"+suffix {
		t.Fatalf("expected default tenant task, got %s", todo.TenantID)
	}

	if err := svcWithDefault.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       todo.ID,
		OperatorID:   leader.ID,
		OperatorName: leader.Name,
		Comment:      "默认租户通过",
	}); err != nil {
		t.Fatalf("approve task with default tenant: %v", err)
	}

	detail, err := svcWithDefault.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get instance detail with default tenant: %v", err)
	}
	if detail.Instance.TenantID != "tenant_default_"+suffix {
		t.Fatalf("expected detail tenant id to use default tenant, got %s", detail.Instance.TenantID)
	}
}

// TestDefaultTenant 单独执行默认租户场景。
func TestDefaultTenant(t *testing.T) {
	runDefaultTenantScenario(t)
}
