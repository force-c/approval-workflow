package store

import (
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// AutoMigrate 自动创建或更新工作流表结构。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Deployment{},
		&model.ProcDef{},
		&model.Node{},
		&model.Edge{},
		&model.RuInstance{},
		&model.RuInstanceNode{},
		&model.RuTask{},
		&model.RuTransition{},
		&model.HiInstance{},
		&model.HiInstanceNode{},
		&model.HiTask{},
		&model.HiTransition{},
	)
}
