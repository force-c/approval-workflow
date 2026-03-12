package workflow

import (
	"github.com/force-gc/approval-workflow/internal/store"
	"gorm.io/gorm"
)

// Migrate 显式执行工作流表结构迁移。
func Migrate(db *gorm.DB) error {
	return store.AutoMigrate(db)
}
