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

type RuInstanceRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.RuInstance) (model.RuInstance, error)
	Update(ctx context.Context, tx *gorm.DB, in model.RuInstance) error
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstance, error)
	DeleteByID(ctx context.Context, tx *gorm.DB, id int64) error
}

type HiInstanceRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.HiInstance) (model.HiInstance, error)
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.HiInstance, error)
}

type RuInstanceNodeRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.RuInstanceNode) (model.RuInstanceNode, error)
	Update(ctx context.Context, tx *gorm.DB, in model.RuInstanceNode) error
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstanceNode, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuInstanceNode, error)
	CountCompletedByNodeCodes(ctx context.Context, tx *gorm.DB, instanceID int64, nodeCodes []string) (int64, error)
	DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error
}

type HiInstanceNodeRepository interface {
	BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.HiInstanceNode) error
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiInstanceNode, error)
}

type RuTaskRepository interface {
	CreateBatch(ctx context.Context, tx *gorm.DB, tasks []model.RuTask) ([]model.RuTask, error)
	GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuTask, error)
	Claim(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, operatorName string, claimedAt any) (bool, error)
	Complete(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, taskStatus string, actionType string, comment string, finishedAt any) (bool, error)
	Update(ctx context.Context, tx *gorm.DB, in model.RuTask) error
	ListPendingByUserOrDynamic(ctx context.Context, tx *gorm.DB, userID string) ([]model.RuTask, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuTask, error)
	DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error
}

type HiTaskRepository interface {
	BatchCreate(ctx context.Context, tx *gorm.DB, tasks []model.HiTask) error
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTask, error)
}

type RuTransitionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.RuTransition) (model.RuTransition, error)
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuTransition, error)
	DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error
}

type HiTransitionRepository interface {
	BatchCreate(ctx context.Context, tx *gorm.DB, transitions []model.HiTransition) error
	ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTransition, error)
}

type Repositories struct {
	Defs            DefRepository
	DefVersions     DefVersionRepository
	Nodes           NodeRepository
	Edges           EdgeRepository
	RuInstances     RuInstanceRepository
	HiInstances     HiInstanceRepository
	RuInstanceNodes RuInstanceNodeRepository
	HiInstanceNodes HiInstanceNodeRepository
	RuTasks         RuTaskRepository
	HiTasks         HiTaskRepository
	RuTransitions   RuTransitionRepository
	HiTransitions   HiTransitionRepository
}

func NewRepositories() Repositories {
	return Repositories{
		Defs:            defRepo{},
		DefVersions:     defVersionRepo{},
		Nodes:           nodeRepo{},
		Edges:           edgeRepo{},
		RuInstances:     ruInstanceRepo{},
		HiInstances:     hiInstanceRepo{},
		RuInstanceNodes: ruInstanceNodeRepo{},
		HiInstanceNodes: hiInstanceNodeRepo{},
		RuTasks:         ruTaskRepo{},
		HiTasks:         hiTaskRepo{},
		RuTransitions:   ruTransitionRepo{},
		HiTransitions:   hiTransitionRepo{},
	}
}

type defRepo struct{}
type defVersionRepo struct{}
type nodeRepo struct{}
type edgeRepo struct{}
type ruInstanceRepo struct{}
type hiInstanceRepo struct{}
type ruInstanceNodeRepo struct{}
type hiInstanceNodeRepo struct{}
type ruTaskRepo struct{}
type hiTaskRepo struct{}
type ruTransitionRepo struct{}
type hiTransitionRepo struct{}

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

func (ruInstanceRepo) Create(ctx context.Context, tx *gorm.DB, in model.RuInstance) (model.RuInstance, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.RuInstance{}, err
	}
	return in, nil
}

func (ruInstanceRepo) Update(ctx context.Context, tx *gorm.DB, in model.RuInstance) error {
	updates := model.RuInstance{
		Status:           in.Status,
		CurrentNodeCodes: in.CurrentNodeCodes,
		Variables:        in.Variables,
		EndedAt:          in.EndedAt,
	}
	return tx.WithContext(ctx).
		Model(&model.RuInstance{}).
		Where("id = ?", in.ID).
		Select("Status", "CurrentNodeCodes", "Variables", "EndedAt").
		Updates(&updates).Error
}

func (ruInstanceRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstance, error) {
	var out model.RuInstance
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuInstance{}, model.ErrInstanceNotFound
		}
		return model.RuInstance{}, err
	}
	return out, nil
}

func (ruInstanceRepo) DeleteByID(ctx context.Context, tx *gorm.DB, id int64) error {
	return tx.WithContext(ctx).Where("id = ?", id).Delete(&model.RuInstance{}).Error
}

func (hiInstanceRepo) Create(ctx context.Context, tx *gorm.DB, in model.HiInstance) (model.HiInstance, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.HiInstance{}, err
	}
	return in, nil
}

func (hiInstanceRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.HiInstance, error) {
	var out model.HiInstance
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.HiInstance{}, model.ErrInstanceNotFound
		}
		return model.HiInstance{}, err
	}
	return out, nil
}

func (ruInstanceNodeRepo) Create(ctx context.Context, tx *gorm.DB, in model.RuInstanceNode) (model.RuInstanceNode, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.RuInstanceNode{}, err
	}
	return in, nil
}

func (ruInstanceNodeRepo) Update(ctx context.Context, tx *gorm.DB, in model.RuInstanceNode) error {
	updates := model.RuInstanceNode{
		Status:        in.Status,
		NodeVariables: in.NodeVariables,
		ActivatedAt:   in.ActivatedAt,
		FinishedAt:    in.FinishedAt,
	}
	return tx.WithContext(ctx).
		Model(&model.RuInstanceNode{}).
		Where("id = ?", in.ID).
		Select("Status", "NodeVariables", "ActivatedAt", "FinishedAt").
		Updates(&updates).Error
}

func (ruInstanceNodeRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstanceNode, error) {
	var out model.RuInstanceNode
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuInstanceNode{}, model.ErrNodeNotFound
		}
		return model.RuInstanceNode{}, err
	}
	return out, nil
}

func (ruInstanceNodeRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuInstanceNode, error) {
	var out []model.RuInstanceNode
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruInstanceNodeRepo) CountCompletedByNodeCodes(ctx context.Context, tx *gorm.DB, instanceID int64, nodeCodes []string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).
		Model(&model.RuInstanceNode{}).
		Where("instance_id = ? AND node_code IN ? AND status = ?", instanceID, nodeCodes, constants.InstanceNodeStatusDone).
		Distinct("node_code").
		Count(&count).Error
	return count, err
}

func (ruInstanceNodeRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	return tx.WithContext(ctx).Where("instance_id = ?", instanceID).Delete(&model.RuInstanceNode{}).Error
}

func (hiInstanceNodeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.HiInstanceNode) error {
	if len(nodes) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&nodes).Error
}

func (hiInstanceNodeRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiInstanceNode, error) {
	var out []model.HiInstanceNode
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTaskRepo) CreateBatch(ctx context.Context, tx *gorm.DB, tasks []model.RuTask) ([]model.RuTask, error) {
	if err := tx.WithContext(ctx).Create(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

func (ruTaskRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuTask, error) {
	var out model.RuTask
	if err := tx.WithContext(ctx).Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuTask{}, model.ErrTaskNotFound
		}
		return model.RuTask{}, err
	}
	return out, nil
}

func (ruTaskRepo) Claim(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, operatorName string, claimedAt any) (bool, error) {
	result := tx.WithContext(ctx).
		Model(&model.RuTask{}).
		Where("id = ? AND task_status = ? AND is_active = ? AND assignee_id = ''", taskID, constants.TaskStatusPending, true).
		Updates(map[string]any{
			"assignee_id":   operatorID,
			"assignee_name": operatorName,
			"claimed_at":    claimedAt,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (ruTaskRepo) Complete(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, taskStatus string, actionType string, comment string, finishedAt any) (bool, error) {
	result := tx.WithContext(ctx).
		Model(&model.RuTask{}).
		Where("id = ? AND task_status = ? AND is_active = ? AND assignee_id = ?", taskID, constants.TaskStatusPending, true, operatorID).
		Updates(map[string]any{
			"task_status": taskStatus,
			"action_type": actionType,
			"comment":     comment,
			"is_active":   false,
			"finished_at": finishedAt,
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (ruTaskRepo) Update(ctx context.Context, tx *gorm.DB, in model.RuTask) error {
	return tx.WithContext(ctx).Model(&model.RuTask{}).Where("id = ?", in.ID).Updates(map[string]any{
		"task_status":   in.TaskStatus,
		"action_type":   in.ActionType,
		"comment":       in.Comment,
		"is_active":     in.IsActive,
		"assignee_id":   in.AssigneeID,
		"assignee_name": in.AssigneeName,
		"claimed_at":    in.ClaimedAt,
		"finished_at":   in.FinishedAt,
	}).Error
}

func (ruTaskRepo) ListPendingByUserOrDynamic(ctx context.Context, tx *gorm.DB, userID string) ([]model.RuTask, error) {
	var out []model.RuTask
	err := tx.WithContext(ctx).
		Where("(assignee_id = ? OR assignee_id = '') AND task_status = ? AND is_active = ?", userID, constants.TaskStatusPending, true).
		Order("id ASC").
		Find(&out).Error
	return out, err
}

func (ruTaskRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuTask, error) {
	var out []model.RuTask
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTaskRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	return tx.WithContext(ctx).Where("instance_id = ?", instanceID).Delete(&model.RuTask{}).Error
}

func (hiTaskRepo) BatchCreate(ctx context.Context, tx *gorm.DB, tasks []model.HiTask) error {
	if len(tasks) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&tasks).Error
}

func (hiTaskRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTask, error) {
	var out []model.HiTask
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTransitionRepo) Create(ctx context.Context, tx *gorm.DB, in model.RuTransition) (model.RuTransition, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.RuTransition{}, err
	}
	return in, nil
}

func (ruTransitionRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuTransition, error) {
	var out []model.RuTransition
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTransitionRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	return tx.WithContext(ctx).Where("instance_id = ?", instanceID).Delete(&model.RuTransition{}).Error
}

func (hiTransitionRepo) BatchCreate(ctx context.Context, tx *gorm.DB, transitions []model.HiTransition) error {
	if len(transitions) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&transitions).Error
}

func (hiTransitionRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTransition, error) {
	var out []model.HiTransition
	err := tx.WithContext(ctx).Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}
