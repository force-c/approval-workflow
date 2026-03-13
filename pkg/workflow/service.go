package workflow

import (
	"context"

	"github.com/force-gc/approval-workflow/internal/engine"
	"github.com/force-gc/approval-workflow/internal/model"
	"github.com/force-gc/approval-workflow/internal/store"
	internaltenant "github.com/force-gc/approval-workflow/internal/tenant"
)

type (
	Def                = model.Deployment
	DefVersion         = model.ProcDef
	Node               = model.Node
	Edge               = model.Edge
	Instance           = model.Instance
	InstanceNode       = model.InstanceNode
	Task               = model.Task
	Transition         = model.Transition
	InstanceDetail     = model.InstanceDetail
	CreateDefInput     = model.CreateDefInput
	PublishDefInput    = model.PublishDefInput
	StartInstanceInput = model.StartInstanceInput
	ClaimTaskInput     = model.ClaimTaskInput
	ApproveTaskInput   = model.ApproveTaskInput
	RejectTaskInput    = model.RejectTaskInput
	ListTodoTasksInput = model.ListTodoTasksInput
)

// Service 定义工作流库对宿主暴露的主接口。
type Service interface {
	CreateDef(ctx context.Context, in CreateDefInput) (Def, error)
	PublishDef(ctx context.Context, in PublishDefInput) (DefVersion, error)
	StartInstance(ctx context.Context, in StartInstanceInput) (Instance, error)
	ClaimTask(ctx context.Context, in ClaimTaskInput) error
	ApproveTask(ctx context.Context, in ApproveTaskInput) error
	RejectTask(ctx context.Context, in RejectTaskInput) error
	GetInstanceDetail(ctx context.Context, instanceID int64) (InstanceDetail, error)
	ListTodoTasks(ctx context.Context, in ListTodoTasksInput) ([]Task, error)
}

// AdminService 定义平台侧只读查询接口。
type AdminService interface {
	GetInstanceDetail(ctx context.Context, scope TenantScope, instanceID int64) (InstanceDetail, error)
	ListDefs(ctx context.Context, scope TenantScope, code string) ([]Def, error)
	ListProcDefs(ctx context.Context, scope TenantScope, deploymentCode string) ([]DefVersion, error)
	ListInstanceTasks(ctx context.Context, scope TenantScope, instanceID int64) ([]Task, error)
	ListInstanceTransitions(ctx context.Context, scope TenantScope, instanceID int64) ([]Transition, error)
}

type service struct {
	engine        *engine.Engine
	defaultTenant string
}

type adminService struct {
	engine        *engine.Engine
	defaultTenant string
}

// New 创建工作流服务。
func New(opts ...Option) (Service, error) {
	cfg, err := buildOptions(opts...)
	if err != nil {
		return nil, err
	}
	return &service{
		engine:        engine.New(cfg.db, cfg.logger, cfg.resolver),
		defaultTenant: cfg.defaultTenant,
	}, nil
}

// NewAdmin 创建平台只读管理服务。
func NewAdmin(opts ...Option) (AdminService, error) {
	cfg, err := buildOptions(opts...)
	if err != nil {
		return nil, err
	}
	return &adminService{
		engine:        engine.New(cfg.db, cfg.logger, cfg.resolver),
		defaultTenant: cfg.defaultTenant,
	}, nil
}

func buildOptions(opts ...Option) (options, error) {
	cfg := options{}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.db == nil {
		return options{}, model.ErrInvalidArgument
	}
	if cfg.autoMigrate {
		if err := store.AutoMigrate(cfg.db); err != nil {
			return options{}, err
		}
	}
	return cfg, nil
}

func withDefaultTenant(ctx context.Context, defaultTenant string) context.Context {
	return internaltenant.WithDefaultTenant(ctx, defaultTenant)
}

func ensureCurrentTenant(ctx context.Context, defaultTenant string) error {
	ctx = withDefaultTenant(ctx, defaultTenant)
	_, err := internaltenant.CurrentTenantID(ctx)
	return err
}

func (s *service) CreateDef(ctx context.Context, in CreateDefInput) (Def, error) {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return Def{}, err
	}
	return s.engine.CreateDef(ctx, in)
}

func (s *service) PublishDef(ctx context.Context, in PublishDefInput) (DefVersion, error) {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return DefVersion{}, err
	}
	return s.engine.PublishDef(ctx, in)
}

func (s *service) StartInstance(ctx context.Context, in StartInstanceInput) (Instance, error) {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return Instance{}, err
	}
	return s.engine.StartInstance(ctx, in)
}

func (s *service) ClaimTask(ctx context.Context, in ClaimTaskInput) error {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return err
	}
	return s.engine.ClaimTask(ctx, in)
}

func (s *service) ApproveTask(ctx context.Context, in ApproveTaskInput) error {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return err
	}
	return s.engine.ApproveTask(ctx, in)
}

func (s *service) RejectTask(ctx context.Context, in RejectTaskInput) error {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return err
	}
	return s.engine.RejectTask(ctx, in)
}

func (s *service) GetInstanceDetail(ctx context.Context, instanceID int64) (InstanceDetail, error) {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return InstanceDetail{}, err
	}
	return s.engine.GetInstanceDetail(ctx, instanceID)
}

func (s *service) ListTodoTasks(ctx context.Context, in ListTodoTasksInput) ([]Task, error) {
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	if err := ensureCurrentTenant(ctx, s.defaultTenant); err != nil {
		return nil, err
	}
	return s.engine.ListTodoTasks(ctx, in)
}

func (s *adminService) GetInstanceDetail(ctx context.Context, scope TenantScope, instanceID int64) (InstanceDetail, error) {
	normalized, err := internaltenant.Scope(scope).Normalize()
	if err != nil {
		return InstanceDetail{}, err
	}
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	return s.engine.GetInstanceDetail(internaltenant.WithScope(ctx, normalized), instanceID)
}

func (s *adminService) ListDefs(ctx context.Context, scope TenantScope, code string) ([]Def, error) {
	normalized, err := internaltenant.Scope(scope).Normalize()
	if err != nil {
		return nil, err
	}
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	return s.engine.ListDefs(internaltenant.WithScope(ctx, normalized), code)
}

func (s *adminService) ListProcDefs(ctx context.Context, scope TenantScope, deploymentCode string) ([]DefVersion, error) {
	normalized, err := internaltenant.Scope(scope).Normalize()
	if err != nil {
		return nil, err
	}
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	return s.engine.ListProcDefs(internaltenant.WithScope(ctx, normalized), deploymentCode)
}

func (s *adminService) ListInstanceTasks(ctx context.Context, scope TenantScope, instanceID int64) ([]Task, error) {
	normalized, err := internaltenant.Scope(scope).Normalize()
	if err != nil {
		return nil, err
	}
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	return s.engine.ListInstanceTasks(internaltenant.WithScope(ctx, normalized), instanceID)
}

func (s *adminService) ListInstanceTransitions(ctx context.Context, scope TenantScope, instanceID int64) ([]Transition, error) {
	normalized, err := internaltenant.Scope(scope).Normalize()
	if err != nil {
		return nil, err
	}
	ctx = withDefaultTenant(ctx, s.defaultTenant)
	return s.engine.ListInstanceTransitions(internaltenant.WithScope(ctx, normalized), instanceID)
}
