package workflow_test

import (
	"context"
	"errors"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runTenantScenario 验证租户内隔离以及管理服务的跨租户只读查询能力。
func runTenantScenario(t *testing.T) {
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	starter := org.addUser("starter", "发起人")
	leader := org.addUser("leader", "组长")
	svc, db := newTestEnv(t, org)

	admin, err := workflow.NewAdmin(
		workflow.WithDB(db),
		workflow.WithAssigneeResolver(testResolver{org: org}),
	)
	if err != nil {
		t.Fatalf("new admin service: %v", err)
	}

	tenantA := workflow.WithTenantID(context.Background(), "tenant_a_"+suffix)
	tenantB := workflow.WithTenantID(context.Background(), "tenant_b_"+suffix)
	deploymentCode := "tenant_isolation_" + suffix

	publishTestDef(t, tenantA, svc, deploymentCode, "租户隔离流程",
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
	publishTestDef(t, tenantB, svc, deploymentCode, "租户隔离流程",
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

	var procDefs []model.ProcDef
	if err := db.Order("tenant_id asc, rev asc").Find(&procDefs).Error; err != nil {
		t.Fatalf("query proc defs: %v", err)
	}
	if len(procDefs) != 2 {
		t.Fatalf("expected 2 proc defs, got %d", len(procDefs))
	}
	if procDefs[0].Rev != 1 || procDefs[1].Rev != 1 {
		t.Fatalf("expected proc def revs to both start from 1, got %d and %d", procDefs[0].Rev, procDefs[1].Rev)
	}

	defs, err := admin.ListDefs(context.Background(), workflow.AllTenantScope(), deploymentCode)
	if err != nil {
		t.Fatalf("admin list defs: %v", err)
	}
	if len(defs) != 2 {
		t.Fatalf("expected 2 deployments across tenants, got %d", len(defs))
	}

	adminProcDefs, err := admin.ListProcDefs(context.Background(), workflow.AllTenantScope(), deploymentCode)
	if err != nil {
		t.Fatalf("admin list proc defs: %v", err)
	}
	if len(adminProcDefs) != 2 {
		t.Fatalf("expected 2 proc defs across tenants, got %d", len(adminProcDefs))
	}
	for _, item := range adminProcDefs {
		if item.Rev != 1 {
			t.Fatalf("expected each tenant first proc def rev = 1, got %d", item.Rev)
		}
	}

	instance, err := svc.StartInstance(tenantA, workflow.StartInstanceInput{
		DeploymentCode: deploymentCode,
		BusinessKey:    "tenant-instance-" + suffix,
		Name:           "租户实例-" + suffix,
		StarterID:      starter.ID,
		StarterName:    starter.Name,
	})
	if err != nil {
		t.Fatalf("start tenant A instance: %v", err)
	}

	if _, err := svc.GetInstanceDetail(tenantB, instance.ID); !errors.Is(err, model.ErrInstanceNotFound) {
		t.Fatalf("expected tenant B to not access tenant A instance, got %v", err)
	}

	if _, err := admin.GetInstanceDetail(context.Background(), workflow.ManyTenantScope("tenant_b_"+suffix), instance.ID); !errors.Is(err, model.ErrInstanceNotFound) {
		t.Fatalf("expected admin scope tenant B to not access tenant A instance, got %v", err)
	}

	detail, err := admin.GetInstanceDetail(context.Background(), workflow.AllTenantScope(), instance.ID)
	if err != nil {
		t.Fatalf("admin get instance detail across tenants: %v", err)
	}
	if detail.Instance.TenantID != "tenant_a_"+suffix {
		t.Fatalf("expected tenant_a instance detail, got %s", detail.Instance.TenantID)
	}

	tasks, err := admin.ListInstanceTasks(context.Background(), workflow.AllTenantScope(), instance.ID)
	if err != nil {
		t.Fatalf("admin list instance tasks across tenants: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task for running instance, got %d", len(tasks))
	}
	if tasks[0].TenantID != "tenant_a_"+suffix {
		t.Fatalf("expected task tenant_a, got %s", tasks[0].TenantID)
	}

	transitions, err := admin.ListInstanceTransitions(context.Background(), workflow.AllTenantScope(), instance.ID)
	if err != nil {
		t.Fatalf("admin list instance transitions across tenants: %v", err)
	}
	if len(transitions) == 0 {
		t.Fatalf("expected transitions for running instance")
	}
	if transitions[0].TenantID != "tenant_a_"+suffix {
		t.Fatalf("expected transition tenant_a, got %s", transitions[0].TenantID)
	}
}

// TestTenant 单独执行多租户隔离与管理查询场景。
func TestTenant(t *testing.T) {
	runTenantScenario(t)
}
