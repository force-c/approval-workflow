package store

import (
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

// AutoMigrate 自动创建或更新工作流表结构。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Def{},
		&model.DefVersion{},
		&model.Node{},
		&model.Edge{},
		&model.Instance{},
		&model.InstanceNode{},
		&model.Task{},
		&model.Transition{},
		&model.TaskHistory{},
	)
}
