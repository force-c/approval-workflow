package tenant

import (
	"context"
	"slices"

	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

type scopeKey struct{}
type defaultTenantKey struct{}

// ScopeMode 表示租户查询作用域。
type ScopeMode int

const (
	// ScopeCurrent 表示使用当前上下文租户。
	ScopeCurrent ScopeMode = iota + 1
	// ScopeMany 表示使用指定租户集合。
	ScopeMany
	// ScopeAll 表示忽略租户过滤，仅允许管理查询使用。
	ScopeAll
)

// Scope 定义一次查询的租户作用域。
type Scope struct {
	Mode      ScopeMode
	TenantIDs []string
}

// Current 返回当前租户作用域。
func Current(tenantID string) Scope {
	return Scope{
		Mode:      ScopeCurrent,
		TenantIDs: []string{tenantID},
	}
}

// Many 返回指定租户集合的作用域。
func Many(tenantIDs []string) Scope {
	return Scope{
		Mode:      ScopeMany,
		TenantIDs: tenantIDs,
	}
}

// All 返回全租户作用域。
func All() Scope {
	return Scope{Mode: ScopeAll}
}

// Normalize 校验并标准化租户作用域。
func (s Scope) Normalize() (Scope, error) {
	switch s.Mode {
	case ScopeCurrent, ScopeMany:
		tenantIDs := make([]string, 0, len(s.TenantIDs))
		for _, tenantID := range s.TenantIDs {
			if tenantID == "" {
				continue
			}
			if !slices.Contains(tenantIDs, tenantID) {
				tenantIDs = append(tenantIDs, tenantID)
			}
		}
		if len(tenantIDs) == 0 {
			return Scope{}, model.ErrTenantRequired
		}
		return Scope{Mode: s.Mode, TenantIDs: tenantIDs}, nil
	case ScopeAll:
		if len(s.TenantIDs) > 0 {
			return Scope{}, model.ErrInvalidTenantScope
		}
		return Scope{Mode: ScopeAll}, nil
	default:
		return Scope{}, model.ErrInvalidTenantScope
	}
}

// WithScope 把租户作用域写入上下文。
func WithScope(ctx context.Context, scope Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, scope)
}

// WithDefaultTenant 把默认租户写入上下文。
func WithDefaultTenant(ctx context.Context, tenantID string) context.Context {
	if tenantID == "" {
		return ctx
	}
	return context.WithValue(ctx, defaultTenantKey{}, tenantID)
}

// ScopeFromContext 从上下文读取租户作用域。
func ScopeFromContext(ctx context.Context) (Scope, bool) {
	scope, ok := ctx.Value(scopeKey{}).(Scope)
	return scope, ok
}

// DefaultTenantFromContext 从上下文读取默认租户。
func DefaultTenantFromContext(ctx context.Context) (string, bool) {
	tenantID, ok := ctx.Value(defaultTenantKey{}).(string)
	return tenantID, ok && tenantID != ""
}

// CurrentTenantID 读取当前上下文中的单租户 ID。
func CurrentTenantID(ctx context.Context) (string, error) {
	scope, ok := ScopeFromContext(ctx)
	if !ok {
		if tenantID, hasDefault := DefaultTenantFromContext(ctx); hasDefault {
			return tenantID, nil
		}
		return "", model.ErrTenantRequired
	}
	scope, err := scope.Normalize()
	if err != nil {
		return "", err
	}
	if scope.Mode != ScopeCurrent {
		return "", model.ErrInvalidTenantScope
	}
	return scope.TenantIDs[0], nil
}

// ApplyToDB 按上下文中的租户作用域给查询追加过滤条件。
func ApplyToDB(ctx context.Context, db *gorm.DB) (*gorm.DB, error) {
	scope, ok := ScopeFromContext(ctx)
	if !ok {
		if tenantID, hasDefault := DefaultTenantFromContext(ctx); hasDefault {
			return db.Where("tenant_id IN ?", []string{tenantID}), nil
		}
		return nil, model.ErrTenantRequired
	}
	scope, err := scope.Normalize()
	if err != nil {
		return nil, err
	}
	switch scope.Mode {
	case ScopeCurrent, ScopeMany:
		return db.Where("tenant_id IN ?", scope.TenantIDs), nil
	case ScopeAll:
		return db, nil
	default:
		return nil, model.ErrInvalidTenantScope
	}
}
