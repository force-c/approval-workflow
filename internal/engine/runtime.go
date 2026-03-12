package engine

import (
	"context"

	"github.com/force-gc/approval-workflow/internal/model"
	"github.com/force-gc/approval-workflow/internal/store"
	"gorm.io/gorm"
)

// Logger 定义引擎依赖的最小日志接口。
type Logger interface {
	Debugw(ctx context.Context, msg string, keysAndValues ...any)
	Infow(ctx context.Context, msg string, keysAndValues ...any)
	Warnw(ctx context.Context, msg string, keysAndValues ...any)
	Errorw(ctx context.Context, msg string, keysAndValues ...any)
}

// Assignee 表示解析后的实际处理人。
type Assignee struct {
	ID   string
	Name string
}

// AssigneeResolver 用于把节点上的审批人配置解析为实际处理人集合。
type AssigneeResolver interface {
	Resolve(ctx context.Context, assigneeType string, assigneeValue string, variables map[string]any) ([]Assignee, error)
}

// Engine 封装流程运行的核心编排逻辑。
type Engine struct {
	db       *gorm.DB
	logger   Logger
	resolver AssigneeResolver
	repos    store.Repositories
}

type graph struct {
	nodes    map[string]model.Node
	outgoing map[string][]model.Edge
	incoming map[string][]model.Edge
}

// New 创建工作流引擎。
func New(db *gorm.DB, logger Logger, resolver AssigneeResolver) *Engine {
	return &Engine{
		db:       db,
		logger:   logger,
		resolver: resolver,
		repos:    store.NewRepositories(),
	}
}
