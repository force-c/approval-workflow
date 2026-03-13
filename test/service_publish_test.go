package workflow_test

import (
	"context"
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

// runPublishScenario 验证部署首次发布后会创建 rev=1 的流程定义，并写入完整快照。
func runPublishScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	svc, db := newTestEnv(t, org)

	deploymentCode := "publish_" + suffix
	if _, err := svc.CreateDef(ctx, workflow.CreateDefInput{
		Code:      deploymentCode,
		Name:      "发布测试流程",
		CreatedBy: "tester",
	}); err != nil {
		t.Fatalf("create deployment: %v", err)
	}

	mustCount(t, db, "wf_re_deployment", 1)
	mustCount(t, db, "wf_re_proc_def", 0)

	nodes := []workflow.Node{
		{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		{NodeCode: "leader", NodeName: "组长审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
		{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
	}
	edges := []workflow.Edge{
		{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
		{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
	}
	version, err := svc.PublishDef(ctx, workflow.PublishDefInput{
		DeploymentCode: deploymentCode,
		Nodes:          nodes,
		Edges:          edges,
		SchemaJSON: map[string]any{
			"form_key": "permission_apply",
		},
		PublishedBy: "tester",
	})
	if err != nil {
		t.Fatalf("publish deployment: %v", err)
	}
	if version.Rev != 1 {
		t.Fatalf("expected first proc def rev = 1, got %d", version.Rev)
	}

	var deployment model.Deployment
	if err := db.WithContext(ctx).Where("code = ?", deploymentCode).First(&deployment).Error; err != nil {
		t.Fatalf("query deployment: %v", err)
	}
	if deployment.CurrentProcDefID != version.ID {
		t.Fatalf("expected current proc def id %d, got %d", version.ID, deployment.CurrentProcDefID)
	}

	var procDef model.ProcDef
	if err := db.WithContext(ctx).Where("id = ?", version.ID).First(&procDef).Error; err != nil {
		t.Fatalf("query proc def: %v", err)
	}
	if procDef.Rev != 1 {
		t.Fatalf("expected persisted proc def rev = 1, got %d", procDef.Rev)
	}

	nodesValue, ok := procDef.SchemaJSON["nodes"].([]any)
	if !ok || len(nodesValue) != len(nodes) {
		t.Fatalf("expected schema_json nodes count %d, got %#v", len(nodes), procDef.SchemaJSON["nodes"])
	}
	edgesValue, ok := procDef.SchemaJSON["edges"].([]any)
	if !ok || len(edgesValue) != len(edges) {
		t.Fatalf("expected schema_json edges count %d, got %#v", len(edges), procDef.SchemaJSON["edges"])
	}

	metaValue, ok := procDef.SchemaJSON["meta"].(map[string]any)
	if !ok {
		t.Fatalf("expected schema_json meta map, got %#v", procDef.SchemaJSON["meta"])
	}
	if metaValue["form_key"] != "permission_apply" {
		t.Fatalf("expected schema_json meta.form_key = permission_apply, got %#v", metaValue["form_key"])
	}
}

// TestPublish 单独执行流程部署发布场景。
func TestPublish(t *testing.T) {
	runPublishScenario(t)
}

// runPublishNextRevScenario 验证同一部署再次发布时会生成 rev=2，并切换当前生效版本。
func runPublishNextRevScenario(t *testing.T) {
	ctx := context.Background()
	suffix := uniqueSuffix(t)
	org := newFakeOrg(suffix)
	svc, db := newTestEnv(t, org)

	deploymentCode := "publish_next_" + suffix
	if _, err := svc.CreateDef(ctx, workflow.CreateDefInput{
		Code:      deploymentCode,
		Name:      "连续发布测试流程",
		CreatedBy: "tester",
	}); err != nil {
		t.Fatalf("create deployment: %v", err)
	}

	firstNodes := []workflow.Node{
		{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		{NodeCode: "leader", NodeName: "组长审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
		{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
	}
	firstEdges := []workflow.Edge{
		{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
		{FromNodeCode: "leader", ToNodeCode: "end", EdgeType: "normal"},
	}
	firstVersion, err := svc.PublishDef(ctx, workflow.PublishDefInput{
		DeploymentCode: deploymentCode,
		Nodes:          firstNodes,
		Edges:          firstEdges,
		SchemaJSON: map[string]any{
			"form_key": "permission_apply_v1",
		},
		PublishedBy: "tester",
	})
	if err != nil {
		t.Fatalf("publish first proc def: %v", err)
	}
	if firstVersion.Rev != 1 {
		t.Fatalf("expected first rev = 1, got %d", firstVersion.Rev)
	}

	secondNodes := []workflow.Node{
		{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		{NodeCode: "leader", NodeName: "组长审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$leader_id"},
		{NodeCode: "manager", NodeName: "主管审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeVariable, AssigneeValue: "$manager_id"},
		{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
	}
	secondEdges := []workflow.Edge{
		{FromNodeCode: "start", ToNodeCode: "leader", EdgeType: "normal"},
		{FromNodeCode: "leader", ToNodeCode: "manager", EdgeType: "normal"},
		{FromNodeCode: "manager", ToNodeCode: "end", EdgeType: "normal"},
	}
	secondVersion, err := svc.PublishDef(ctx, workflow.PublishDefInput{
		DeploymentCode: deploymentCode,
		Nodes:          secondNodes,
		Edges:          secondEdges,
		SchemaJSON: map[string]any{
			"form_key": "permission_apply_v2",
		},
		PublishedBy: "tester",
	})
	if err != nil {
		t.Fatalf("publish second proc def: %v", err)
	}
	if secondVersion.Rev != 2 {
		t.Fatalf("expected second rev = 2, got %d", secondVersion.Rev)
	}

	mustCount(t, db, "wf_re_proc_def", 2)

	var deployment model.Deployment
	if err := db.WithContext(ctx).Where("code = ?", deploymentCode).First(&deployment).Error; err != nil {
		t.Fatalf("query deployment: %v", err)
	}
	if deployment.CurrentProcDefID != secondVersion.ID {
		t.Fatalf("expected current proc def id %d, got %d", secondVersion.ID, deployment.CurrentProcDefID)
	}

	var procDefs []model.ProcDef
	if err := db.WithContext(ctx).Order("rev asc").Find(&procDefs, "deployment_id = ?", deployment.ID).Error; err != nil {
		t.Fatalf("query proc defs: %v", err)
	}
	if len(procDefs) != 2 {
		t.Fatalf("expected 2 proc defs, got %d", len(procDefs))
	}
	if procDefs[0].Rev != 1 || procDefs[0].Status != constants.DefStatusInactive {
		t.Fatalf("expected first proc def rev=1 inactive, got rev=%d status=%s", procDefs[0].Rev, procDefs[0].Status)
	}
	if procDefs[1].Rev != 2 || procDefs[1].Status != constants.DefStatusActive {
		t.Fatalf("expected second proc def rev=2 active, got rev=%d status=%s", procDefs[1].Rev, procDefs[1].Status)
	}

	nodesValue, ok := procDefs[1].SchemaJSON["nodes"].([]any)
	if !ok || len(nodesValue) != len(secondNodes) {
		t.Fatalf("expected second schema_json nodes count %d, got %#v", len(secondNodes), procDefs[1].SchemaJSON["nodes"])
	}
	edgesValue, ok := procDefs[1].SchemaJSON["edges"].([]any)
	if !ok || len(edgesValue) != len(secondEdges) {
		t.Fatalf("expected second schema_json edges count %d, got %#v", len(secondEdges), procDefs[1].SchemaJSON["edges"])
	}
}

// TestPublishNextRev 单独执行流程部署连续发布场景。
func TestPublishNextRev(t *testing.T) {
	runPublishNextRevScenario(t)
}
