package workflow

import (
	"github.com/force-gc/approval-workflow/internal/engine"
	"gorm.io/gorm"
)

type Logger = engine.Logger
type Assignee = engine.Assignee
type AssigneeResolver = engine.AssigneeResolver

type options struct {
	db            *gorm.DB
	logger        Logger
	autoMigrate   bool
	resolver      AssigneeResolver
	defaultTenant string
}

// Option 定义服务构造选项。
type Option func(*options)

// WithDB 注入宿主已经初始化好的数据库连接。
func WithDB(db *gorm.DB) Option {
	return func(o *options) {
		o.db = db
	}
}

// WithLogger 注入宿主日志实现。
func WithLogger(logger Logger) Option {
	return func(o *options) {
		o.logger = logger
	}
}

// WithAutoMigrate 控制构造服务时是否自动建表。
func WithAutoMigrate(enabled bool) Option {
	return func(o *options) {
		o.autoMigrate = enabled
	}
}

// WithAssigneeResolver 注入审批人解析器。
func WithAssigneeResolver(resolver AssigneeResolver) Option {
	return func(o *options) {
		o.resolver = resolver
	}
}

// WithDefaultTenant 配置默认租户。
// 当上下文中没有显式传入租户时，业务服务会回退到该租户。
func WithDefaultTenant(tenantID string) Option {
	return func(o *options) {
		o.defaultTenant = tenantID
	}
}
