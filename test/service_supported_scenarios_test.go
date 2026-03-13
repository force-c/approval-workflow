package workflow_test

import "testing"

// TestSupportedScenarios 作为测试目录入口说明，列出当前已覆盖的审批场景。
func TestSupportedScenarios(t *testing.T) {
	t.Log("已覆盖场景:")
	t.Log("1. 单人线性审批: TestLinear")
	t.Log("2. 条件分支审批: TestGateway")
	t.Log("3. 并行审批: TestParallel")
	t.Log("4. 驳回后修改重提: TestRejectResubmit")
	t.Log("5. 流程结束归档: TestArchive")
	t.Log("6. 快照共享审批: TestAssignmentSnapshot")
	t.Log("7. 动态角色共享审批与认领: TestAssignmentDynamic")
	t.Log("8. 快照共享审批认领: TestSnapshotSharedClaim")
}
