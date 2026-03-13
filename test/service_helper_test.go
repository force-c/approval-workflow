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

type fakeUser struct {
	ID    string
	Name  string
	Roles []string
}

type fakeOrg struct {
	suffix      string
	Users       map[string]fakeUser
	RoleMembers map[string][]string
}

func newFakeOrg(suffix string) *fakeOrg {
	return &fakeOrg{
		suffix:      suffix,
		Users:       make(map[string]fakeUser),
		RoleMembers: make(map[string][]string),
	}
}

// addUser 向测试组织中注册用户，并绑定到指定角色。
func (o *fakeOrg) addUser(alias string, name string, roles ...string) fakeUser {
	user := fakeUser{
		ID:    alias + "_" + o.suffix,
		Name:  name,
		Roles: append([]string(nil), roles...),
	}
	o.Users[alias] = user
	for _, role := range roles {
		o.RoleMembers[role] = append(o.RoleMembers[role], user.ID)
	}
	return user
}

// user 返回测试组织中的用户。
func (o *fakeOrg) user(alias string) fakeUser {
	return o.Users[alias]
}

type testResolver struct {
	org *fakeOrg
}

func (r testResolver) Resolve(_ context.Context, assigneeType string, assigneeValue string, variables map[string]any) ([]workflow.Assignee, error) {
	switch assigneeType {
	case constants.AssigneeTypeUserID:
		return []workflow.Assignee{{ID: assigneeValue, Name: assigneeValue}}, nil
	case constants.AssigneeTypeRoleID:
		memberIDs := r.org.RoleMembers[assigneeValue]
		out := make([]workflow.Assignee, 0, len(memberIDs))
		for _, memberID := range memberIDs {
			out = append(out, workflow.Assignee{ID: memberID, Name: memberID})
		}
		return out, nil
	case constants.AssigneeTypeVariable:
		value, ok := variables[strings.TrimPrefix(assigneeValue, "$")]
		if !ok {
			return nil, nil
		}
		switch v := value.(type) {
		case string:
			return []workflow.Assignee{{ID: v, Name: v}}, nil
		case []string:
			out := make([]workflow.Assignee, 0, len(v))
			for _, item := range v {
				out = append(out, workflow.Assignee{ID: item, Name: item})
			}
			return out, nil
		case []any:
			out := make([]workflow.Assignee, 0, len(v))
			for _, item := range v {
				if text, ok := item.(string); ok {
					out = append(out, workflow.Assignee{ID: text, Name: text})
				}
			}
			return out, nil
		}
	}
	return nil, nil
}

func newTestEnv(t *testing.T, org *fakeOrg) (workflow.Service, *gorm.DB) {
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
		DROP TABLE IF EXISTS wf_re_proc_def CASCADE;
		DROP TABLE IF EXISTS wf_re_deployment CASCADE;
	`).Error; err != nil {
		t.Fatalf("reset workflow tables: %v", err)
	}

	svc, err := workflow.New(
		workflow.WithDB(db),
		workflow.WithAutoMigrate(true),
		workflow.WithAssigneeResolver(testResolver{org: org}),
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

func tenantCtx(suffix string) context.Context {
	return workflow.WithTenantID(context.Background(), "tenant_"+suffix)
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
		DeploymentCode: code,
		Nodes:          nodes,
		Edges:          edges,
		PublishedBy:    "tester",
	}); err != nil {
		t.Fatalf("publish def: %v", err)
	}
}

// mustTodo 要求当前用户只有一条待办。
func mustTodo(t *testing.T, ctx context.Context, svc workflow.Service, org *fakeOrg, alias string) workflow.Task {
	t.Helper()

	user := org.user(alias)
	tasks, err := svc.ListTodoTasks(ctx, workflow.ListTodoTasksInput{
		UserID: user.ID,
		Roles:  user.Roles,
	})
	if err != nil {
		t.Fatalf("list todo tasks: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected one todo task for %s, got %d", user.ID, len(tasks))
	}
	return tasks[0]
}

// mustNoTodo 要求当前用户没有待办。
func mustNoTodo(t *testing.T, ctx context.Context, svc workflow.Service, org *fakeOrg, alias string) {
	t.Helper()

	user := org.user(alias)
	tasks, err := svc.ListTodoTasks(ctx, workflow.ListTodoTasksInput{
		UserID: user.ID,
		Roles:  user.Roles,
	})
	if err != nil {
		t.Fatalf("list todo tasks: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected no todo tasks for %s, got %d", user.ID, len(tasks))
	}
}

// mustCount 校验指定表中的记录数。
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
