package workflow

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type testResolver struct{}

func (testResolver) Resolve(_ context.Context, assigneeType string, assigneeValue string, variables map[string]any) ([]Assignee, error) {
	switch assigneeType {
	case constants.AssigneeTypeUserID:
		return []Assignee{{ID: assigneeValue, Name: assigneeValue}}, nil
	case constants.AssigneeTypeVariable:
		value, ok := variables[strings.TrimPrefix(assigneeValue, "$")]
		if !ok {
			return nil, nil
		}
		if userID, ok := value.(string); ok {
			return []Assignee{{ID: userID, Name: userID}}, nil
		}
	}
	return nil, nil
}

func newTestService(t *testing.T) Service {
	t.Helper()

	const dsn = "host=127.0.0.1 port=5433 user=postgres password=post123 dbname=workflow sslmode=disable"

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}

	// 每个测试都重建工作流表，避免旧表结构和旧数据污染当前场景。
	if err := db.Exec(`
		DROP TABLE IF EXISTS wf_task_his CASCADE;
		DROP TABLE IF EXISTS wf_transition CASCADE;
		DROP TABLE IF EXISTS wf_task CASCADE;
		DROP TABLE IF EXISTS wf_instance_node CASCADE;
		DROP TABLE IF EXISTS wf_instance CASCADE;
		DROP TABLE IF EXISTS wf_edge CASCADE;
		DROP TABLE IF EXISTS wf_node CASCADE;
		DROP TABLE IF EXISTS wf_def_version CASCADE;
		DROP TABLE IF EXISTS wf_def CASCADE;
	`).Error; err != nil {
		t.Fatalf("reset workflow tables: %v", err)
	}

	svc, err := New(
		WithDB(db),
		WithAutoMigrate(true),
		WithAssigneeResolver(testResolver{}),
	)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	return svc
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
func publishTestDef(t *testing.T, ctx context.Context, svc Service, code string, name string, nodes []Node, edges []Edge) {
	t.Helper()

	if _, err := svc.CreateDef(ctx, CreateDefInput{
		Code:      code,
		Name:      name,
		CreatedBy: "tester",
	}); err != nil {
		t.Fatalf("create def: %v", err)
	}

	if _, err := svc.PublishDef(ctx, PublishDefInput{
		DefCode:     code,
		Nodes:       nodes,
		Edges:       edges,
		PublishedBy: "tester",
	}); err != nil {
		t.Fatalf("publish def: %v", err)
	}
}

// mustTodo 要求当前处理人只有一条待办，用于简化测试断言。
func mustTodo(t *testing.T, ctx context.Context, svc Service, assigneeID string) Task {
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
func mustNoTodo(t *testing.T, ctx context.Context, svc Service, assigneeID string) {
	t.Helper()

	tasks, err := svc.ListTodoTasks(ctx, assigneeID)
	if err != nil {
		t.Fatalf("list todo tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no todo tasks for %s, got %d", assigneeID, len(tasks))
	}
}
