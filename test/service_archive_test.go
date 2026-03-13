package workflow_test

import (
	"testing"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
)

func Test1(t *testing.T) {

	strings, i := maxLen("abcabcabababc")
	t.Log(i)
	t.Log(strings)
}

func maxLen(s string) ([]string, int) {

	last := make(map[byte]int)
	l, res := 0, 0
	results := []string{}
	for r := 0; r < len(s); r++ {
		ch := s[r]
		if i, ok := last[ch]; ok {
			if i+1 > l {
				l = i + 1
			}
		}
		last[ch] = r
		curLen := r - l + 1
		if curLen > res {
			res = curLen
			results = []string{s[l : r+1]}
		} else if curLen == res {
			results = append(results, s[l:r+1])
		}
	}
	return results, res

}

// runArchiveScenario 演示流程结束后，运行时数据会从 ru 表迁移到 hi 表。
func runArchiveScenario(t *testing.T) {
	suffix := uniqueSuffix(t)
	ctx := tenantCtx(suffix)
	org := newFakeOrg(suffix)
	reviewer := org.addUser("reviewer", "审批人")
	starter := org.addUser("starter", "发起人")
	svc, db := newTestEnv(t, org)

	defCode := "archive_demo_" + suffix

	publishTestDef(t, ctx, svc, defCode, "归档演示流程",
		[]workflow.Node{
			{NodeCode: "start", NodeName: "开始", NodeType: constants.NodeTypeStart, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
			{NodeCode: "review", NodeName: "审批", NodeType: constants.NodeTypeUserTask, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeUserID, AssigneeValue: reviewer.ID},
			{NodeCode: "end", NodeName: "结束", NodeType: constants.NodeTypeEnd, GatewayMode: constants.GatewayModeNone, AssigneeType: constants.AssigneeTypeNone},
		},
		[]workflow.Edge{
			{FromNodeCode: "start", ToNodeCode: "review", EdgeType: "normal"},
			{FromNodeCode: "review", ToNodeCode: "end", EdgeType: "normal"},
		},
	)

	instance, err := svc.StartInstance(ctx, workflow.StartInstanceInput{
		DeploymentCode: defCode,
		BusinessKey:    "archive-" + suffix,
		Name:           "归档验证-" + suffix,
		StarterID:      starter.ID,
		StarterName:    starter.Name,
	})
	if err != nil {
		t.Fatalf("start archive instance: %v", err)
	}

	reviewTask := mustTodo(t, ctx, svc, org, "reviewer")
	if err := svc.ApproveTask(ctx, workflow.ApproveTaskInput{
		TaskID:       reviewTask.ID,
		OperatorID:   reviewer.ID,
		OperatorName: "审批人",
		Comment:      "同意",
	}); err != nil {
		t.Fatalf("approve review task: %v", err)
	}

	detail, err := svc.GetInstanceDetail(ctx, instance.ID)
	if err != nil {
		t.Fatalf("get archive instance detail: %v", err)
	}
	if detail.Instance.Status != constants.InstanceStatusCompleted {
		t.Fatalf("expected completed instance, got %s", detail.Instance.Status)
	}

	mustCount(t, db, "wf_ru_instance", 0)
	mustCount(t, db, "wf_ru_instance_node", 0)
	mustCount(t, db, "wf_ru_task", 0)
	mustCount(t, db, "wf_ru_transition", 0)

	mustCount(t, db, "wf_hi_instance", 1)
	mustCount(t, db, "wf_hi_instance_node", 3)
	mustCount(t, db, "wf_hi_task", 1)
	mustCount(t, db, "wf_hi_transition", 4)
}

// TestArchive 单独执行归档场景。
func TestArchive(t *testing.T) {
	runArchiveScenario(t)
}
