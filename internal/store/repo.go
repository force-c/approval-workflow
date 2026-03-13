package store

import (
	"context"
	"errors"

	"github.com/force-gc/approval-workflow/internal/constants"
	"github.com/force-gc/approval-workflow/internal/model"
	internaltenant "github.com/force-gc/approval-workflow/internal/tenant"
	"gorm.io/gorm"
)

type DefRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.Deployment) (model.Deployment, error)
	GetByCode(ctx context.Context, tx *gorm.DB, code string) (model.Deployment, error)
	List(ctx context.Context, tx *gorm.DB, code string) ([]model.Deployment, error)
	UpdateCurrentProcDef(ctx context.Context, tx *gorm.DB, deploymentID int64, procDefID int64, updatedBy string) error
}

type DefVersionRepository interface {
	Create(ctx context.Context, tx *gorm.DB, in model.ProcDef) (model.ProcDef, error)
	GetCurrentByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) (model.ProcDef, error)
	ListByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) ([]model.ProcDef, error)
	GetMaxRev(ctx context.Context, tx *gorm.DB, deploymentID int64) (int, error)
	DeactivateByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) error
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

func scopedDB(ctx context.Context, tx *gorm.DB) (*gorm.DB, error) {
	return internaltenant.ApplyToDB(ctx, tx.WithContext(ctx))
}

func (defRepo) Create(ctx context.Context, tx *gorm.DB, in model.Deployment) (model.Deployment, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.Deployment{}, err
	}
	return in, nil
}

func (defRepo) GetByCode(ctx context.Context, tx *gorm.DB, code string) (model.Deployment, error) {
	var out model.Deployment
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.Deployment{}, err
	}
	if err := db.Where("code = ?", code).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.Deployment{}, model.ErrDefNotFound
		}
		return model.Deployment{}, err
	}
	return out, nil
}

func (defRepo) List(ctx context.Context, tx *gorm.DB, code string) ([]model.Deployment, error) {
	var out []model.Deployment
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	if code != "" {
		db = db.Where("code = ?", code)
	}
	err = db.Order("tenant_id ASC, id ASC").Find(&out).Error
	return out, err
}

func (defRepo) UpdateCurrentProcDef(ctx context.Context, tx *gorm.DB, deploymentID int64, procDefID int64, updatedBy string) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.
		Model(&model.Deployment{}).
		Where("id = ?", deploymentID).
		Updates(map[string]any{
			"status":              constants.DefStatusActive,
			"current_proc_def_id": procDefID,
			"updated_by":          updatedBy,
		}).Error
}

func (defVersionRepo) Create(ctx context.Context, tx *gorm.DB, in model.ProcDef) (model.ProcDef, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.ProcDef{}, err
	}
	return in, nil
}

func (defVersionRepo) GetCurrentByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) (model.ProcDef, error) {
	var out model.ProcDef
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.ProcDef{}, err
	}
	if err := db.
		Where("deployment_id = ? AND status = ?", deploymentID, constants.DefStatusActive).
		Order("rev DESC").
		First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.ProcDef{}, model.ErrDefNoVersion
		}
		return model.ProcDef{}, err
	}
	return out, nil
}

func (defVersionRepo) ListByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) ([]model.ProcDef, error) {
	var out []model.ProcDef
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("deployment_id = ?", deploymentID).Order("rev ASC, id ASC").Find(&out).Error
	return out, err
}

func (defVersionRepo) GetMaxRev(ctx context.Context, tx *gorm.DB, deploymentID int64) (int, error) {
	type row struct {
		Rev int
	}
	var out row
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return 0, err
	}
	if err := db.
		Model(&model.ProcDef{}).
		Select("COALESCE(MAX(rev), 0) AS rev").
		Where("deployment_id = ?", deploymentID).
		Scan(&out).Error; err != nil {
		return 0, err
	}
	return out.Rev, nil
}

func (defVersionRepo) DeactivateByDeploymentID(ctx context.Context, tx *gorm.DB, deploymentID int64) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.
		Model(&model.ProcDef{}).
		Where("deployment_id = ? AND status = ?", deploymentID, constants.DefStatusActive).
		Update("status", constants.DefStatusInactive).Error
}

func (nodeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.Node) error {
	return tx.WithContext(ctx).Create(&nodes).Error
}

func (nodeRepo) ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Node, error) {
	var out []model.Node
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("proc_def_id = ?", versionID).Order("sort_no ASC, id ASC").Find(&out).Error
	return out, err
}

func (edgeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, edges []model.Edge) error {
	return tx.WithContext(ctx).Create(&edges).Error
}

func (edgeRepo) ListByVersionID(ctx context.Context, tx *gorm.DB, versionID int64) ([]model.Edge, error) {
	var out []model.Edge
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("proc_def_id = ?", versionID).Order("priority ASC, id ASC").Find(&out).Error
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
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.
		Model(&model.RuInstance{}).
		Where("id = ?", in.ID).
		Select("Status", "CurrentNodeCodes", "Variables", "EndedAt").
		Updates(&updates).Error
}

func (ruInstanceRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstance, error) {
	var out model.RuInstance
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.RuInstance{}, err
	}
	if err := db.Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuInstance{}, model.ErrInstanceNotFound
		}
		return model.RuInstance{}, err
	}
	return out, nil
}

func (ruInstanceRepo) DeleteByID(ctx context.Context, tx *gorm.DB, id int64) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.Where("id = ?", id).Delete(&model.RuInstance{}).Error
}

func (hiInstanceRepo) Create(ctx context.Context, tx *gorm.DB, in model.HiInstance) (model.HiInstance, error) {
	if err := tx.WithContext(ctx).Create(&in).Error; err != nil {
		return model.HiInstance{}, err
	}
	return in, nil
}

func (hiInstanceRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.HiInstance, error) {
	var out model.HiInstance
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.HiInstance{}, err
	}
	if err := db.Where("id = ?", id).First(&out).Error; err != nil {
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
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.
		Model(&model.RuInstanceNode{}).
		Where("id = ?", in.ID).
		Select("Status", "NodeVariables", "ActivatedAt", "FinishedAt").
		Updates(&updates).Error
}

func (ruInstanceNodeRepo) GetByID(ctx context.Context, tx *gorm.DB, id int64) (model.RuInstanceNode, error) {
	var out model.RuInstanceNode
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.RuInstanceNode{}, err
	}
	if err := db.Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuInstanceNode{}, model.ErrNodeNotFound
		}
		return model.RuInstanceNode{}, err
	}
	return out, nil
}

func (ruInstanceNodeRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuInstanceNode, error) {
	var out []model.RuInstanceNode
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruInstanceNodeRepo) CountCompletedByNodeCodes(ctx context.Context, tx *gorm.DB, instanceID int64, nodeCodes []string) (int64, error) {
	var count int64
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return 0, err
	}
	err = db.
		Model(&model.RuInstanceNode{}).
		Where("instance_id = ? AND node_code IN ? AND status = ?", instanceID, nodeCodes, constants.InstanceNodeStatusDone).
		Distinct("node_code").
		Count(&count).Error
	return count, err
}

func (ruInstanceNodeRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.Where("instance_id = ?", instanceID).Delete(&model.RuInstanceNode{}).Error
}

func (hiInstanceNodeRepo) BatchCreate(ctx context.Context, tx *gorm.DB, nodes []model.HiInstanceNode) error {
	if len(nodes) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&nodes).Error
}

func (hiInstanceNodeRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiInstanceNode, error) {
	var out []model.HiInstanceNode
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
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
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return model.RuTask{}, err
	}
	if err := db.Where("id = ?", id).First(&out).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.RuTask{}, model.ErrTaskNotFound
		}
		return model.RuTask{}, err
	}
	return out, nil
}

func (ruTaskRepo) Claim(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, operatorName string, claimedAt any) (bool, error) {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return false, err
	}
	result := db.
		Model(&model.RuTask{}).
		Where("id = ? AND task_status = ? AND is_active = ? AND assignee_id = ''", taskID, constants.TaskStatusPending, true).
		Updates(map[string]any{
			"assignee_id":   operatorID,
			"assignee_name": operatorName,
			"claimed_at":    claimedAt,
			"rev":           gorm.Expr("rev + 1"),
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (ruTaskRepo) Complete(ctx context.Context, tx *gorm.DB, taskID int64, operatorID string, taskStatus string, actionType string, comment string, finishedAt any) (bool, error) {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return false, err
	}
	result := db.
		Model(&model.RuTask{}).
		Where("id = ? AND task_status = ? AND is_active = ? AND assignee_id = ?", taskID, constants.TaskStatusPending, true, operatorID).
		Updates(map[string]any{
			"task_status": taskStatus,
			"action_type": actionType,
			"comment":     comment,
			"is_active":   false,
			"finished_at": finishedAt,
			"rev":         gorm.Expr("rev + 1"),
		})
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected == 1, nil
}

func (ruTaskRepo) Update(ctx context.Context, tx *gorm.DB, in model.RuTask) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.Model(&model.RuTask{}).Where("id = ?", in.ID).Updates(map[string]any{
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
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.
		Where("(assignee_id = ? OR assignee_id = '') AND task_status = ? AND is_active = ?", userID, constants.TaskStatusPending, true).
		Order("id ASC").
		Find(&out).Error
	return out, err
}

func (ruTaskRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.RuTask, error) {
	var out []model.RuTask
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTaskRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.Where("instance_id = ?", instanceID).Delete(&model.RuTask{}).Error
}

func (hiTaskRepo) BatchCreate(ctx context.Context, tx *gorm.DB, tasks []model.HiTask) error {
	if len(tasks) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&tasks).Error
}

func (hiTaskRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTask, error) {
	var out []model.HiTask
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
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
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}

func (ruTransitionRepo) DeleteByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) error {
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return err
	}
	return db.Where("instance_id = ?", instanceID).Delete(&model.RuTransition{}).Error
}

func (hiTransitionRepo) BatchCreate(ctx context.Context, tx *gorm.DB, transitions []model.HiTransition) error {
	if len(transitions) == 0 {
		return nil
	}
	return tx.WithContext(ctx).Create(&transitions).Error
}

func (hiTransitionRepo) ListByInstanceID(ctx context.Context, tx *gorm.DB, instanceID int64) ([]model.HiTransition, error) {
	var out []model.HiTransition
	db, err := scopedDB(ctx, tx)
	if err != nil {
		return nil, err
	}
	err = db.Where("instance_id = ?", instanceID).Order("id ASC").Find(&out).Error
	return out, err
}
