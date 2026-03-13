package workflow_test

import "testing"

// TestSupportedScenarios 统一编排当前已支持的审批场景。
func TestSupportedScenarios(t *testing.T) {
	t.Run("publish", runPublishScenario)
	t.Run("publish_next_rev", runPublishNextRevScenario)
	t.Run("tenant", runTenantScenario)
	t.Run("default_tenant", runDefaultTenantScenario)
	t.Run("linear", runLinearScenario)
	t.Run("gateway_exclusive", runExclusiveGatewayScenario)
	t.Run("gateway_parallel", runParallelGatewayScenario)
	t.Run("reject_resubmit", runRejectResubmitScenario)
	t.Run("archive", runArchiveScenario)
	t.Run("assignment_snapshot", runAssignmentSnapshotScenario)
	t.Run("assignment_dynamic_claim", runAssignmentDynamicScenario)
	t.Run("assignment_snapshot_claim", runSnapshotSharedClaimScenario)
}
