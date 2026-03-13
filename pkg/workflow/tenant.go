package workflow

import (
	"context"

	internaltenant "github.com/force-gc/approval-workflow/internal/tenant"
)

type (
	TenantScopeMode = internaltenant.ScopeMode
	TenantScope     = internaltenant.Scope
)

const (
	TenantScopeCurrent = internaltenant.ScopeCurrent
	TenantScopeMany    = internaltenant.ScopeMany
	TenantScopeAll     = internaltenant.ScopeAll
)

// WithTenantID 把当前租户写入上下文，供业务服务使用。
func WithTenantID(ctx context.Context, tenantID string) context.Context {
	return internaltenant.WithScope(ctx, internaltenant.Current(tenantID))
}

// CurrentTenantScope 返回当前租户作用域。
func CurrentTenantScope(tenantID string) TenantScope {
	return internaltenant.Current(tenantID)
}

// ManyTenantScope 返回指定租户集合的查询作用域。
func ManyTenantScope(tenantIDs ...string) TenantScope {
	return internaltenant.Many(tenantIDs)
}

// AllTenantScope 返回全租户查询作用域。
func AllTenantScope() TenantScope {
	return internaltenant.All()
}
