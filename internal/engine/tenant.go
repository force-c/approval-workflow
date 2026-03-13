package engine

import (
	"context"

	internaltenant "github.com/force-gc/approval-workflow/internal/tenant"
)

func currentTenantID(ctx context.Context) (string, error) {
	return internaltenant.CurrentTenantID(ctx)
}
