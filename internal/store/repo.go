package store

import (
	"context"
	"errors"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	"gorm.io/gorm"
)

type DefRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.Def) (model.Def, error)
	GetByCode(ctx context.Context, tx *gorm.DB, code string) (model.Def, error)
	UpdateCurrentVersion(ctx context.Context, tx *gorm.DB, defID int64, versionID int64, versionNo int, updatedBy string) error
}

type DefVersionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.DefVersion) (model.DefVersion, error)
	GetCurrentByDefID(ctx context.Context, tx *gorm.DB, defID int64) (model.DefVersion, error)
	GetMaxVersionNo(ctx context.Context, tx *gorm.DB, defID int64) (int, error)
	DeactivateByDefID(ctx context.Context, tx *gorm.DB, defID int64) error
}

type NodeRepository interface {
	BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.Node) error
	ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Node, error)
}

type EdgeRepository interface {
	BatchCreate(ctx context.Context, tx *gorm.DB, edges []model.Edge) error
	ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Edge, error)
}

type InstanceRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.Instance) (model.Instance, error)
	Update(ctx context.Context, tx *gorm.DB, in model.Instance) error
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.Instance, error)
}

type InstanceNodeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.InstanceNode) (model.InstanceNode, error)
	Update(ctx context.Context, tx *gorm.DB, in model.InstanceNode) error
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.InstanceNode, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.InstanceNode, error)
	CountCompletedByNodeCodes(ctx context.Context, tx *gorm.DB, instanceID int64, nodeCodes []string) (int64, error)
}

type TaskRepository interface {
	CreateBatch(ctx context.Context, tx *gorm.DB, tasks []model.Task) ([]model.Task, error)
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.Task, error)
	Update(ctx context.Context, tx *gorm.DB, in model.Task) error
	ListTodoByAssignee(ctx context.Context, tx *gorm.DB, assigneeID string) ([]model.Task, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.Task, error)
}

type TransitionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.Transition) (model.Transition, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.Transition, error)
}

type TaskHistoryRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.TaskHistory) (model.TaskHistory, error)
}

type Repositories struct {
	Defs          DefRepository
	DefVersions   DefVersionRepository
	Nodes         NodeRepository
	Edges         EdgeRepository
	Instances     InstanceRepository
	InstanceNodes InstanceNodeRepository
	Tasks         TaskRepository
	Transitions   TransitionRepository
	TaskHistories TaskHistoryRepository
}

func NewRepositories() Repositories {
	return Repositories{
		Defs:          defRepo{},
		DefVersions:   defVersionRepo{},
		Nodes:         nodeRepo{},
		Edges:         edgeRepo{},
		Instances:     instanceRepo{},
		InstanceNodes: instanceNodeRepo{},
		Tasks:         taskRepo{},
		Transitions:   transitionRepo{},
		TaskHistories: taskHistoryRepo{},
	}
}

type defRepo struct{}
type defVersionRepo struct{}
type nodeRepo struct{}
type edgeRepo struct{}
type instanceRepo struct{}
type instanceNodeRepo struct{}
type taskRepo struct{}
type transitionRepo struct{}
type taskHistoryRepo struct{}

func (defRepo) Create(ctx context.Context, tx *gorm.DB, in model.Def) (model.Def, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.Def{}, err
	}
	return in, nil
}

func (defRepo) GetByCode(ctx context.Context, tx *gorm.DB, code string) (model.Def, error) {
	var out model.Def
	if err := tx.WithContext(ctx).Where("code = ?", code).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Def{}, model.ErrDefNotFound
		}
		return model.Def{}, err
	}
	return out, nil
}

func (defRepo) UpdateCurrentVersion(ctx context.Context, tx *gorm.DB, defID int64, versionID int64, versionNo int, updatedBy string) error {
	return tx.WithContext(ctx).
		Model(&model.Def{}).
		Where("id = ?", defID).
		Updates(map[string]any{
			"status":             constants.DefStatusActive,
			"current_version":    versionNo,
			"current_version_id": versionID,
			"updated_by":         updatedBy,
		}).Error
}

func (defVersionRepo) Create(ctx context.Context, tx *gorm.DB, in model.DefVersion) (model.DefVersion, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.DefVersion{}, err
	}
	return in, nil
}

func (defVersionRepo) GetCurrentByDefID(ctx context.Context, tx *gorm.DB, defID int64) (model.DefVersion, error) {
	var out model.DefVersion
	if err := tx.WithContext(ctx).
		Where("def_id = ? AND status = ?", defID, constants.DefStatusActive).
		Order("version_no DESC").
		First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.DefVersion{}, model.ErrDefNoVersion
		}
		return model.DefVersion{}, err
	}
	return out, nil
}

func (defVersionRepo) GetMaxVersionNo(ctx context.Context, tx *gorm.DB, defID int64) (int, error) {
	type row struct {
		VersionNo int
	}
	var out row
	if err := tx.WithContext(ctx).
		Model(&model.DefVersion{}).
		Select("COALESCE(MAX(version_no), 0) AS version_no").
		Where("def_id = ?", defID).
		Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.VersionNo, nil
}

func (defVersionRepo) DeactivateByDefID(ctx context.Context, tx *gorm.DB, defID int64) error {
	return tx.WithContext(ctx).
		Model(&model.DefVersion{}).
		Where("def_id = ? AND status = ?", defID, constants.DefStatusActive).
		Update("status", constants.DefStatusInactive).Error
}

func (nodeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.Node) error {
	return tx.WithContext(ctx).Create(&nodes).Error
}

func (nodeRepo) ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Node, error) {
	var out []model.Node
	err := tx.WithContext(ctx).Where("def_version_id = ?", versionID).Order("sort_no ASC, id ASC").Find(&out).Error
	return out, err
}

func (edgeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, edges []model.Edge) error {
	return tx.WithContext(ctx).Create(&edges).Error
}

func (edgeRepo) ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Edge, error) {
	var out []model.Edge
	err := tx.WithContext(ctx).Where("def_version_id = ?", versionID).Order("priority ASC, id ASC").Find(&out).Error
	return out, err
}

func (instanceRepo) Create(ctx context.Context, tx *gorm.DB, in model.Instance) (model.Instance, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.Instance{}, err
	}
	return in, nil
}

func (instanceRepo) Update(ctx context.Context, tx *gorm.DB, in model.Instance) error {
	updates := model.Instance{
		Status:           in.Status,
		CurrentNodeCodes: in.CurrentNodeCodes,
		Variables:        in.Variables,
		EndedAt:          in.EndedAt,
	}
	return tx.WithContext(ctx).
		Model(&model.Instance{}).
		Where("id = ?", in.ID).
		Select("Status", "CurrentNodeCodes", "Variables", "EndedAt").
		Updates(&updates).Error
}

func (instanceRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.Instance, error) {
	var out model.Instance
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Instance{}, model.ErrInstanceNotFound
		}
		return model.Instance{}, err
	}
	return out, nil
}

func (instanceNodeRepo) Create(ctx context.Context, tx *gorm.DB, in model.InstanceNode) (model.InstanceNode, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.InstanceNode{}, err
	}
	return in, nil
}

func (instanceNodeRepo) Update(ctx context.Context, tx *gorm.DB, in model.InstanceNode) error {
	updates := model.InstanceNode{
		Status:        in.Status,
		NodeVariables: in.NodeVariables,
		ActivatedAt:   in.ActivatedAt,
		FinishedAt:    in.FinishedAt,
	}
	return tx.WithContext(ctx).
		Model(&model.InstanceNode{}).
		Where("id = ?", in.ID).
		Select("Status", "NodeVariables", "ActivatedAt", "FinishedAt").
		Updates(&updates).Error
}

func (instanceNodeRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.InstanceNode, error) {
	var out model.InstanceNode
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.InstanceNode{}, model.ErrNodeNotFound
		}
		return model.InstanceNode{}, err
	}
	return out, nil
}

func (instanceNodeRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.InstanceNode, error) {
	var out []model.InstanceNode
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (instanceNodeRepo) CountCompletedByNodeCodes(ctx context.Context, tx *gorm.DB, instanceID int64, nodeCodes []string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).
		Model(&model.InstanceNode{}).
		Where("instance_id = ? AND node_code IN ? AND status = ?", instanceID, nodeCodes, constants.InstanceNodeStatusDone).
		Distinct("node_code").
		Count(&count).Error
	return count, err
}

func (taskRepo) CreateBatch(ctx context.Context, tx *gorm.DB, tasks []model.Task) ([]model.Task, error) {
	if err := tx.WithContext(ctx).Create(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (taskRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.Task, error) {
	var out model.Task
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Task{}, model.ErrTaskNotFound
		}
		return model.Task{}, err
	}
	return out, nil
}

func (taskRepo) Update(ctx context.Context, tx *gorm.DB, in model.Task) error {
	return tx.WithContext(ctx).Model(&model.Task{}).Where("id = ?", in.ID).Updates(map[string]any{
		"task_status": in.TaskStatus,
		"action_type": in.ActionType,
		"comment":     in.Comment,
		"is_active":   in.IsActive,
		"finished_at": in.FinishedAt,
	}).Error
}

func (taskRepo) ListTodoByAssignee(ctx context.Context, tx *gorm.DB, assigneeID string) ([]model.Task, error) {
	var out []model.Task
	err := tx.WithContext(ctx).
		Where("assignee_id = ? AND task_status = ? AND is_active = ?", assigneeID, constants.TaskStatusPending, true).
		Order("id ASC").
		Find(&out).Error
	return out, err
}

func (taskRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.Task, error) {
	var out []model.Task
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (transitionRepo) Create(ctx context.Context, tx *gorm.DB, in model.Transition) (model.Transition, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.Transition{}, err
	}
	return in, nil
}

func (transitionRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.Transition, error) {
	var out []model.Transition
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (taskHistoryRepo) Create(ctx context.Context, tx *gorm.DB, in model.TaskHistory) (model.TaskHistory, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.TaskHistory{}, err
	}
	return in, nil
}
