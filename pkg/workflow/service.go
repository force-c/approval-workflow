package workflow

import (
	"context"

	"github.com/force-gc/approval-workflow/internal/engine"
	"github.com/force-gc/approval-workflow/internal/model"
	"github.com/force-gc/approval-workflow/internal/store"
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

type service struct {
	engine *engine.Engine
}

// New 创建工作流服务。
func New(opts ...Option) (Service, error) {
	cfg := options{}
	for _, opt := range opts {
		opt(&cfg)
	}
	if cfg.db == nil {
		return nil, model.ErrInvalidArgument
	}
	if cfg.autoMigrate {
		if err := store.AutoMigrate(cfg.db); err != nil {
			return nil, err
		}
	}

	return &service{
		engine: engine.New(cfg.db, cfg.logger, cfg.resolver),
	}, nil
}

func (s *service) CreateDef(ctx context.Context, in CreateDefInput) (Def, error) {
	return s.engine.CreateDef(ctx, in)
}

func (s *service) PublishDef(ctx context.Context, in PublishDefInput) (DefVersion, error) {
	return s.engine.PublishDef(ctx, in)
}

func (s *service) StartInstance(ctx context.Context, in StartInstanceInput) (Instance, error) {
	return s.engine.StartInstance(ctx, in)
}

func (s *service) ClaimTask(ctx context.Context, in ClaimTaskInput) error {
	return s.engine.ClaimTask(ctx, in)
}

func (s *service) ApproveTask(ctx context.Context, in ApproveTaskInput) error {
	return s.engine.ApproveTask(ctx, in)
}

func (s *service) RejectTask(ctx context.Context, in RejectTaskInput) error {
	return s.engine.RejectTask(ctx, in)
}

func (s *service) GetInstanceDetail(ctx context.Context, instanceID int64) (InstanceDetail, error) {
	return s.engine.GetInstanceDetail(ctx, instanceID)
}

func (s *service) ListTodoTasks(ctx context.Context, in ListTodoTasksInput) ([]Task, error) {
	return s.engine.ListTodoTasks(ctx, in)
}
