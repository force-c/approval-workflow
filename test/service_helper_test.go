package workflow_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	workflow "github.com/force-gc/approval-workflow/pkg/workflow"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type testResolver struct{}

func (testResolver) Resolve(_ context.Context, assigneeType string, assigneeValue string, variables map[string]any) ([]workflow.Assignee, error) {
	switch assigneeType {
	case constants.AssigneeTypeUserID:
		return []workflow.Assignee{{ID: assigneeValue, Name: assigneeValue}}, nil
	case constants.AssigneeTypeVariable:
		value, ok := variables[strings.TrimPrefix(assigneeValue, "$")]
		if !ok {
			return nil, nil
		}
		if userID, ok := value.(string); ok {
			return []workflow.Assignee{{ID: userID, Name: userID}}, nil
		}
	}
	return nil, nil
}

func newTestEnv(t *testing.T) (workflow.Service, *gorm.DB) {
	t.Helper()

	const dsn = "host=127.0.0.1 port=5433 user=postgres password=post123 dbname=postgres sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}

	if err := db.Exec(`
		DROP TABLE IF EXISTS wf_hi_transition CASCADE;
		DROP TABLE IF EXISTS wf_hi_task CASCADE;
		DROP TABLE IF EXISTS wf_hi_instance_node CASCADE;
		DROP TABLE IF EXISTS wf_hi_instance CASCADE;
		DROP TABLE IF EXISTS wf_ru_transition CASCADE;
		DROP TABLE IF EXISTS wf_ru_task CASCADE;
		DROP TABLE IF EXISTS wf_ru_instance_node CASCADE;
		DROP TABLE IF EXISTS wf_ru_instance CASCADE;
		DROP TABLE IF EXISTS wf_re_edge CASCADE;
		DROP TABLE IF EXISTS wf_re_node CASCADE;
		DROP TABLE IF EXISTS wf_re_def_version CASCADE;
		DROP TABLE IF EXISTS wf_re_def CASCADE;
	`).Error; err != nil {
		t.Fatalf("reset workflow tables: %v", err)
	}

	svc, err := workflow.New(
		workflow.WithDB(db),
		workflow.WithAutoMigrate(true),
		workflow.WithAssigneeResolver(testResolver{}),
	)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return svc, db
}

func uniqueSuffix(t *testing.T) string {
	t.Helper()
	name := strings.ToLower(strings.ReplaceAll(t.Name(), "/", "_"))
	name = strings.ReplaceAll(name, " ", "_")
	if len(name) > 12 {
		name = name[:12]
	}
	return name + "_" + time.Now().Format("150405000")
}

// publishTestDef 创建并发布测试流程定义。
func publishTestDef(t *testing.T, ctx context.Context, svc workflow.Service, code string, name string, nodes []workflow.Node, edges []workflow.Edge) {
	t.Helper()

	if _, err := svc.CreateDef(ctx, workflow.CreateDefInput{
		Code:      code,
		Name:      name,
		CreatedBy: "tester",
	}); err != nil {
		t.Fatalf("create def: %v", err)
	}

	if _, err := svc.PublishDef(ctx, workflow.PublishDefInput{
		DefCode:     code,
		Nodes:       nodes,
		Edges:       edges,
		PublishedBy: "tester",
	}); err != nil {
		t.Fatalf("publish def: %v", err)
	}
}

// mustTodo 要求当前处理人只有一条待办。
func mustTodo(t *testing.T, ctx context.Context, svc workflow.Service, assigneeID string) workflow.Task {
	t.Helper()

	tasks, err := svc.ListTodoTasks(ctx, assigneeID)
	if err != nil {
		t.Fatalf("list todo tasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one todo task for %s, got %d", assigneeID, len(tasks))
	}
	return tasks[0]
}

// mustNoTodo 要求当前处理人没有待办。
func mustNoTodo(t *testing.T, ctx context.Context, svc workflow.Service, assigneeID string) {
	t.Helper()

	tasks, err := svc.ListTodoTasks(ctx, assigneeID)
	if err != nil {
		t.Fatalf("list todo tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no todo tasks for %s, got %d", assigneeID, len(tasks))
	}
}

func mustCount(t *testing.T, db *gorm.DB, table string, want int64) {
	t.Helper()

	var got int64
	if err := db.Table(table).Count(&got).Error; err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	if got != want {
		t.Fatalf("expected %s count %d, got %d", table, want, got)
	}
}
