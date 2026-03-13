package model

import (
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
)

// Deployment 对应流程部署主表 `wf_re_deployment`。
type Deployment struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement"`                                                // 主键
	TenantID         string    `gorm:"column:tenant_id;size:64;not null;uniqueIndex:uk_deployment_code,priority:1;index"` // 租户 ID
	Code             string    `gorm:"column:code;size:64;not null;uniqueIndex:uk_deployment_code,priority:2"`            // 流程编码
	Name             string    `gorm:"column:name;size:128;not null"`                                                     // 流程名称
	Category         string    `gorm:"column:category;size:64"`                                                           // 流程分类
	Status           string    `gorm:"column:status;size:16;not null"`                                                    // 定义状态
	CurrentProcDefID int64     `gorm:"column:current_proc_def_id;not null;default:0"`                                     // 当前生效定义 ID
	Remark           string    `gorm:"column:remark;type:text"`                                                           // 备注
	CreatedBy        string    `gorm:"column:created_by;size:64;not null"`                                                // 创建人
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`                                                  // 创建时间
	UpdatedBy        string    `gorm:"column:updated_by;size:64;not null"`                                                // 更新人
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime"`                                                  // 更新时间
}

func (Deployment) TableName() string { return "wf_re_deployment" }

// ProcDef 对应流程定义表 `wf_re_proc_def`。
type ProcDef struct {
	ID             int64      `gorm:"column:id;primaryKey;autoIncrement"`                                               // 主键
	TenantID       string     `gorm:"column:tenant_id;size:64;not null;index;uniqueIndex:uk_deploy_procdef,priority:1"` // 租户 ID
	DeploymentID   int64      `gorm:"column:deployment_id;not null;index;uniqueIndex:uk_deploy_procdef,priority:2"`     // 流程部署 ID
	Rev            int        `gorm:"column:rev;not null;uniqueIndex:uk_deploy_procdef,priority:3"`                     // 定义版本号
	Status         string     `gorm:"column:status;size:16;not null"`                                                   // 定义状态
	SchemaJSON     JSONMap    `gorm:"column:schema_json"`                                                               // 定义快照
	PublishedBy    string     `gorm:"column:published_by;size:64"`                                                      // 发布人
	PublishedAt    *time.Time `gorm:"column:published_at"`                                                              // 发布时间
	CreatedBy      string     `gorm:"column:created_by;size:64;not null"`                                               // 创建人
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime"`                                                 // 创建时间
	UpdatedBy      string     `gorm:"column:updated_by;size:64;not null"`                                               // 更新人
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime"`                                                 // 更新时间
	DeploymentCode string     `gorm:"-"`                                                                                // 运行期冗余部署编码
	DeploymentName string     `gorm:"-"`                                                                                // 运行期冗余部署名称
	Nodes          []Node     `gorm:"-"`                                                                                // 定义下节点集合
	Edges          []Edge     `gorm:"-"`                                                                                // 定义下连线集合
}

func (ProcDef) TableName() string { return "wf_re_proc_def" }

// Node 对应节点定义表 `wf_re_node`。
type Node struct {
	ID              int64     `gorm:"column:id;primaryKey;autoIncrement"`                                                  // 主键
	TenantID        string    `gorm:"column:tenant_id;size:64;not null;index;uniqueIndex:uk_node_procdef_code,priority:1"` // 租户 ID
	DeploymentID    int64     `gorm:"column:deployment_id;not null;index"`                                                 // 部署 ID
	ProcDefID       int64     `gorm:"column:proc_def_id;not null;index;uniqueIndex:uk_node_procdef_code,priority:2"`       // 定义 ID
	NodeCode        string    `gorm:"column:node_code;size:64;not null;uniqueIndex:uk_node_procdef_code,priority:3"`       // 节点编码
	NodeName        string    `gorm:"column:node_name;size:128;not null"`                                                  // 节点名称
	NodeType        string    `gorm:"column:node_type;size:24;not null"`                                                   // 节点类型
	GatewayMode     string    `gorm:"column:gateway_mode;size:16;not null"`                                                // 网关模式
	AssigneeType    string    `gorm:"column:assignee_type;size:24;not null"`                                               // 审批人类型
	AssigneeValue   string    `gorm:"column:assignee_value;type:text"`                                                     // 审批人配置值
	AllowFreeReject bool      `gorm:"column:allow_free_reject;not null;default:false"`                                     // 是否允许自由驳回
	NodeConfig      JSONMap   `gorm:"column:node_config"`                                                                  // 节点扩展配置
	SortNo          int       `gorm:"column:sort_no;not null;default:0"`                                                   // 排序号
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`                                                    // 创建时间
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`                                                    // 更新时间
}

func (Node) TableName() string { return "wf_re_node" }

// Edge 对应连线定义表 `wf_re_edge`。
type Edge struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement"`           // 主键
	TenantID      string    `gorm:"column:tenant_id;size:64;not null;index"`      // 租户 ID
	DeploymentID  int64     `gorm:"column:deployment_id;not null;index"`          // 部署 ID
	ProcDefID     int64     `gorm:"column:proc_def_id;not null;index"`            // 定义 ID
	FromNodeCode  string    `gorm:"column:from_node_code;size:64;not null;index"` // 来源节点编码
	ToNodeCode    string    `gorm:"column:to_node_code;size:64;not null"`         // 目标节点编码
	EdgeType      string    `gorm:"column:edge_type;size:16;not null"`            // 连线类型
	ConditionExpr string    `gorm:"column:condition_expr;type:text"`              // 条件表达式
	Priority      int       `gorm:"column:priority;not null;default:0"`           // 优先级
	EdgeName      string    `gorm:"column:edge_name;size:128"`                    // 连线名称
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`             // 创建时间
}

func (Edge) TableName() string { return "wf_re_edge" }

// Instance 对外暴露实例视图。
type Instance struct {
	ID               int64
	TenantID         string
	DeploymentID     int64
	ProcDefID        int64
	ProcDefCode      string
	ProcDefName      string
	ProcDefRev       int
	BusinessKey      string
	Name             string
	StarterID        string
	StarterName      string
	Status           string
	CurrentNodeCodes []string
	Variables        map[string]any
	StartedAt        time.Time
	EndedAt          *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// RuInstance 对应运行中实例表 `wf_ru_instance`。
type RuInstance struct {
	ID               int64       `gorm:"column:id;primaryKey;autoIncrement"`          // 主键
	TenantID         string      `gorm:"column:tenant_id;size:64;not null;index"`     // 租户 ID
	DeploymentID     int64       `gorm:"column:deployment_id;not null;index"`         // 部署 ID
	ProcDefID        int64       `gorm:"column:proc_def_id;not null;index"`           // 定义 ID
	ProcDefCode      string      `gorm:"column:proc_def_code;size:64;not null;index"` // 冗余定义编码
	ProcDefName      string      `gorm:"column:proc_def_name;size:128;not null"`      // 冗余定义名称
	ProcDefRev       int         `gorm:"column:proc_def_rev;not null"`                // 冗余定义版本号
	BusinessKey      string      `gorm:"column:business_key;size:128;index"`          // 业务主键
	Name             string      `gorm:"column:name;size:256;not null"`               // 实例名称
	StarterID        string      `gorm:"column:starter_id;size:64;not null;index"`    // 发起人 ID
	StarterName      string      `gorm:"column:starter_name;size:128"`                // 发起人名称
	Status           string      `gorm:"column:status;size:24;not null;index"`        // 实例状态
	CurrentNodeCodes JSONStrings `gorm:"column:current_node_codes"`                   // 当前活跃节点
	Variables        JSONMap     `gorm:"column:variables"`                            // 实例级变量
	StartedAt        time.Time   `gorm:"column:started_at;not null"`                  // 启动时间
	EndedAt          *time.Time  `gorm:"column:ended_at"`                             // 结束时间
	CreatedAt        time.Time   `gorm:"column:created_at;autoCreateTime"`            // 创建时间
	UpdatedAt        time.Time   `gorm:"column:updated_at;autoUpdateTime"`            // 更新时间
}

func (RuInstance) TableName() string { return "wf_ru_instance" }

// HiInstance 对应历史实例表 `wf_hi_instance`。
type HiInstance struct {
	ID               int64       `gorm:"column:id;primaryKey"`                        // 主键
	TenantID         string      `gorm:"column:tenant_id;size:64;not null;index"`     // 租户 ID
	DeploymentID     int64       `gorm:"column:deployment_id;not null;index"`         // 部署 ID
	ProcDefID        int64       `gorm:"column:proc_def_id;not null;index"`           // 定义 ID
	ProcDefCode      string      `gorm:"column:proc_def_code;size:64;not null;index"` // 冗余定义编码
	ProcDefName      string      `gorm:"column:proc_def_name;size:128;not null"`      // 冗余定义名称
	ProcDefRev       int         `gorm:"column:proc_def_rev;not null"`                // 冗余定义版本号
	BusinessKey      string      `gorm:"column:business_key;size:128;index"`          // 业务主键
	Name             string      `gorm:"column:name;size:256;not null"`               // 实例名称
	StarterID        string      `gorm:"column:starter_id;size:64;not null;index"`    // 发起人 ID
	StarterName      string      `gorm:"column:starter_name;size:128"`                // 发起人名称
	Status           string      `gorm:"column:status;size:24;not null;index"`        // 实例状态
	CurrentNodeCodes JSONStrings `gorm:"column:current_node_codes"`                   // 当前活跃节点
	Variables        JSONMap     `gorm:"column:variables"`                            // 实例级变量
	StartedAt        time.Time   `gorm:"column:started_at;not null"`                  // 启动时间
	EndedAt          *time.Time  `gorm:"column:ended_at"`                             // 结束时间
	CreatedAt        time.Time   `gorm:"column:created_at"`                           // 创建时间
	UpdatedAt        time.Time   `gorm:"column:updated_at"`                           // 更新时间
	ArchivedAt       *time.Time  `gorm:"column:archived_at"`                          // 归档时间
}

func (HiInstance) TableName() string { return "wf_hi_instance" }

// InstanceNode 对外暴露实例节点视图。
type InstanceNode struct {
	ID            int64
	TenantID      string
	InstanceID    int64
	ProcDefID     int64
	NodeCode      string
	NodeName      string
	NodeType      string
	FromNodeCode  string
	Status        string
	NodeVariables map[string]any
	TokenNo       string
	BatchNo       string
	ActivatedAt   *time.Time
	FinishedAt    *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// RuInstanceNode 对应运行中实例节点表 `wf_ru_instance_node`。
type RuInstanceNode struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement"`      // 主键
	TenantID      string     `gorm:"column:tenant_id;size:64;not null;index"` // 租户 ID
	InstanceID    int64      `gorm:"column:instance_id;not null;index"`       // 实例 ID
	ProcDefID     int64      `gorm:"column:proc_def_id;not null;index"`       // 定义 ID
	NodeCode      string     `gorm:"column:node_code;size:64;not null"`       // 节点编码
	NodeName      string     `gorm:"column:node_name;size:128;not null"`      // 节点名称
	NodeType      string     `gorm:"column:node_type;size:24;not null"`       // 节点类型
	FromNodeCode  string     `gorm:"column:from_node_code;size:64"`           // 进入来源节点
	Status        string     `gorm:"column:status;size:24;not null;index"`    // 节点运行状态
	NodeVariables JSONMap    `gorm:"column:node_variables"`                   // 节点级变量
	TokenNo       string     `gorm:"column:token_no;size:64"`                 // 并行令牌
	BatchNo       string     `gorm:"column:batch_no;size:64"`                 // 批次号
	ActivatedAt   *time.Time `gorm:"column:activated_at"`                     // 激活时间
	FinishedAt    *time.Time `gorm:"column:finished_at"`                      // 完成时间
	CreatedAt     time.Time  `gorm:"column:created_at;autoCreateTime"`        // 创建时间
	UpdatedAt     time.Time  `gorm:"column:updated_at;autoUpdateTime"`        // 更新时间
}

func (RuInstanceNode) TableName() string { return "wf_ru_instance_node" }

// HiInstanceNode 对应历史实例节点表 `wf_hi_instance_node`。
type HiInstanceNode struct {
	ID            int64      `gorm:"column:id;primaryKey"`                    // 主键
	TenantID      string     `gorm:"column:tenant_id;size:64;not null;index"` // 租户 ID
	InstanceID    int64      `gorm:"column:instance_id;not null;index"`       // 实例 ID
	ProcDefID     int64      `gorm:"column:proc_def_id;not null;index"`       // 定义 ID
	NodeCode      string     `gorm:"column:node_code;size:64;not null"`       // 节点编码
	NodeName      string     `gorm:"column:node_name;size:128;not null"`      // 节点名称
	NodeType      string     `gorm:"column:node_type;size:24;not null"`       // 节点类型
	FromNodeCode  string     `gorm:"column:from_node_code;size:64"`           // 进入来源节点
	Status        string     `gorm:"column:status;size:24;not null;index"`    // 节点运行状态
	NodeVariables JSONMap    `gorm:"column:node_variables"`                   // 节点级变量
	TokenNo       string     `gorm:"column:token_no;size:64"`                 // 并行令牌
	BatchNo       string     `gorm:"column:batch_no;size:64"`                 // 批次号
	ActivatedAt   *time.Time `gorm:"column:activated_at"`                     // 激活时间
	FinishedAt    *time.Time `gorm:"column:finished_at"`                      // 完成时间
	CreatedAt     time.Time  `gorm:"column:created_at"`                       // 创建时间
	UpdatedAt     time.Time  `gorm:"column:updated_at"`                       // 更新时间
	ArchivedAt    *time.Time `gorm:"column:archived_at"`                      // 归档时间
}

func (HiInstanceNode) TableName() string { return "wf_hi_instance_node" }

// Task 对外暴露任务视图。
type Task struct {
	ID             int64
	TenantID       string
	InstanceID     int64
	InstanceNodeID int64
	ProcDefID      int64
	NodeCode       string
	NodeName       string
	TaskName       string
	AssignmentMode string
	AssigneeID     string
	AssigneeName   string
	CandidateUsers []string
	CandidateRoles []string
	TaskStatus     string
	ActionType     string
	Comment        string
	FromNodeCode   string
	BatchNo        string
	IsActive       bool
	Rev            int64
	ClaimedAt      *time.Time
	FinishedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// RuTask 对应运行中任务表 `wf_ru_task`。
type RuTask struct {
	ID             int64       `gorm:"column:id;primaryKey;autoIncrement"`                                     // 主键
	TenantID       string      `gorm:"column:tenant_id;size:64;not null;index:idx_task_todo,priority:1;index"` // 租户 ID
	InstanceID     int64       `gorm:"column:instance_id;not null;index"`                                      // 实例 ID
	InstanceNodeID int64       `gorm:"column:instance_node_id;not null;index"`                                 // 实例节点 ID
	ProcDefID      int64       `gorm:"column:proc_def_id;not null;index"`                                      // 定义 ID
	NodeCode       string      `gorm:"column:node_code;size:64;not null"`                                      // 节点编码
	NodeName       string      `gorm:"column:node_name;size:128;not null"`                                     // 节点名称
	TaskName       string      `gorm:"column:task_name;size:128;not null"`                                     // 任务名称
	AssignmentMode string      `gorm:"column:assignment_mode;size:24;not null;index:idx_task_todo,priority:2"` // 分配模式
	AssigneeID     string      `gorm:"column:assignee_id;size:64;index:idx_task_todo,priority:3"`              // 处理人 ID
	AssigneeName   string      `gorm:"column:assignee_name;size:128"`                                          // 处理人名称
	CandidateUsers JSONStrings `gorm:"column:candidate_users"`                                                 // 候选用户集合
	CandidateRoles JSONStrings `gorm:"column:candidate_roles"`                                                 // 候选角色标识
	TaskStatus     string      `gorm:"column:task_status;size:24;not null;index:idx_task_todo,priority:4"`     // 任务状态
	ActionType     string      `gorm:"column:action_type;size:24"`                                             // 最终动作
	Comment        string      `gorm:"column:comment;type:text"`                                               // 审批意见
	FromNodeCode   string      `gorm:"column:from_node_code;size:64"`                                          // 来源节点编码
	BatchNo        string      `gorm:"column:batch_no;size:64"`                                                // 批次号
	IsActive       bool        `gorm:"column:is_active;not null;default:true;index:idx_task_todo,priority:5"`  // 是否有效待办
	Rev            int64       `gorm:"column:rev;not null;default:1"`                                          // 乐观锁版本号
	ClaimedAt      *time.Time  `gorm:"column:claimed_at"`                                                      // 认领时间
	FinishedAt     *time.Time  `gorm:"column:finished_at"`                                                     // 完成时间
	CreatedAt      time.Time   `gorm:"column:created_at;autoCreateTime"`                                       // 创建时间
	UpdatedAt      time.Time   `gorm:"column:updated_at;autoUpdateTime"`                                       // 更新时间
}

func (RuTask) TableName() string { return "wf_ru_task" }

// HiTask 对应历史任务表 `wf_hi_task`。
type HiTask struct {
	ID             int64       `gorm:"column:id;primaryKey"`                                                   // 主键
	TenantID       string      `gorm:"column:tenant_id;size:64;not null;index:idx_task_todo,priority:1;index"` // 租户 ID
	InstanceID     int64       `gorm:"column:instance_id;not null;index"`                                      // 实例 ID
	InstanceNodeID int64       `gorm:"column:instance_node_id;not null;index"`                                 // 实例节点 ID
	ProcDefID      int64       `gorm:"column:proc_def_id;not null;index"`                                      // 定义 ID
	NodeCode       string      `gorm:"column:node_code;size:64;not null"`                                      // 节点编码
	NodeName       string      `gorm:"column:node_name;size:128;not null"`                                     // 节点名称
	TaskName       string      `gorm:"column:task_name;size:128;not null"`                                     // 任务名称
	AssignmentMode string      `gorm:"column:assignment_mode;size:24;not null;index:idx_task_todo,priority:2"` // 分配模式
	AssigneeID     string      `gorm:"column:assignee_id;size:64;index:idx_task_todo,priority:3"`              // 处理人 ID
	AssigneeName   string      `gorm:"column:assignee_name;size:128"`                                          // 处理人名称
	CandidateUsers JSONStrings `gorm:"column:candidate_users"`                                                 // 候选用户集合
	CandidateRoles JSONStrings `gorm:"column:candidate_roles"`                                                 // 候选角色标识
	TaskStatus     string      `gorm:"column:task_status;size:24;not null;index:idx_task_todo,priority:4"`     // 任务状态
	ActionType     string      `gorm:"column:action_type;size:24"`                                             // 最终动作
	Comment        string      `gorm:"column:comment;type:text"`                                               // 审批意见
	FromNodeCode   string      `gorm:"column:from_node_code;size:64"`                                          // 来源节点编码
	BatchNo        string      `gorm:"column:batch_no;size:64"`                                                // 批次号
	IsActive       bool        `gorm:"column:is_active;not null;default:true;index:idx_task_todo,priority:5"`  // 是否有效待办
	Rev            int64       `gorm:"column:rev;not null;default:1"`                                          // 乐观锁版本号
	ClaimedAt      *time.Time  `gorm:"column:claimed_at"`                                                      // 认领时间
	FinishedAt     *time.Time  `gorm:"column:finished_at"`                                                     // 完成时间
	CreatedAt      time.Time   `gorm:"column:created_at"`                                                      // 创建时间
	UpdatedAt      time.Time   `gorm:"column:updated_at"`                                                      // 更新时间
	ArchivedAt     *time.Time  `gorm:"column:archived_at"`                                                     // 归档时间
}

func (HiTask) TableName() string { return "wf_hi_task" }

// Transition 对外暴露流转视图。
type Transition struct {
	ID                int64
	TenantID          string
	InstanceID        int64
	InstanceNodeID    int64
	TaskID            int64
	TransitionType    string
	FromNodeCode      string
	ToNodeCode        string
	OperatorID        string
	OperatorName      string
	Comment           string
	VariablesSnapshot map[string]any
	CreatedAt         time.Time
}

// RuTransition 对应运行中轨迹表 `wf_ru_transition`。
type RuTransition struct {
	ID                int64     `gorm:"column:id;primaryKey;autoIncrement"`                                           // 主键
	TenantID          string    `gorm:"column:tenant_id;size:64;not null;index:idx_transition_time,priority:1;index"` // 租户 ID
	InstanceID        int64     `gorm:"column:instance_id;not null;index:idx_transition_time,priority:2"`             // 实例 ID
	InstanceNodeID    int64     `gorm:"column:instance_node_id;not null"`                                             // 实例节点 ID
	TaskID            int64     `gorm:"column:task_id"`                                                               // 关联任务 ID
	TransitionType    string    `gorm:"column:transition_type;size:24;not null"`                                      // 流转类型
	FromNodeCode      string    `gorm:"column:from_node_code;size:64"`                                                // 来源节点编码
	ToNodeCode        string    `gorm:"column:to_node_code;size:64"`                                                  // 目标节点编码
	OperatorID        string    `gorm:"column:operator_id;size:64"`                                                   // 操作人 ID
	OperatorName      string    `gorm:"column:operator_name;size:128"`                                                // 操作人名称
	Comment           string    `gorm:"column:comment;type:text"`                                                     // 操作意见
	VariablesSnapshot JSONMap   `gorm:"column:variables_snapshot"`                                                    // 变量快照
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime;index:idx_transition_time,priority:3"`        // 发生时间
}

func (RuTransition) TableName() string { return "wf_ru_transition" }

// HiTransition 对应历史轨迹表 `wf_hi_transition`。
type HiTransition struct {
	ID                int64      `gorm:"column:id;primaryKey"`                                                         // 主键
	TenantID          string     `gorm:"column:tenant_id;size:64;not null;index:idx_transition_time,priority:1;index"` // 租户 ID
	InstanceID        int64      `gorm:"column:instance_id;not null;index:idx_transition_time,priority:2"`             // 实例 ID
	InstanceNodeID    int64      `gorm:"column:instance_node_id;not null"`                                             // 实例节点 ID
	TaskID            int64      `gorm:"column:task_id"`                                                               // 关联任务 ID
	TransitionType    string     `gorm:"column:transition_type;size:24;not null"`                                      // 流转类型
	FromNodeCode      string     `gorm:"column:from_node_code;size:64"`                                                // 来源节点编码
	ToNodeCode        string     `gorm:"column:to_node_code;size:64"`                                                  // 目标节点编码
	OperatorID        string     `gorm:"column:operator_id;size:64"`                                                   // 操作人 ID
	OperatorName      string     `gorm:"column:operator_name;size:128"`                                                // 操作人名称
	Comment           string     `gorm:"column:comment;type:text"`                                                     // 操作意见
	VariablesSnapshot JSONMap    `gorm:"column:variables_snapshot"`                                                    // 变量快照
	CreatedAt         time.Time  `gorm:"column:created_at;index:idx_transition_time,priority:3"`                       // 发生时间
	ArchivedAt        *time.Time `gorm:"column:archived_at"`                                                           // 归档时间
}

func (HiTransition) TableName() string { return "wf_hi_transition" }

// InstanceDetail 聚合实例详情和轨迹信息，屏蔽运行态与历史态差异。
type InstanceDetail struct {
	Instance    Instance
	Nodes       []InstanceNode
	Tasks       []Task
	Transitions []Transition
}

// CreateDefInput 创建流程定义入参。
type CreateDefInput struct {
	Code      string
	Name      string
	Category  string
	Remark    string
	CreatedBy string
}

// PublishDefInput 发布流程版本入参。
type PublishDefInput struct {
	DeploymentCode string
	Nodes          []Node
	Edges          []Edge
	SchemaJSON     map[string]any
	PublishedBy    string
}

// StartInstanceInput 发起流程实例入参。
type StartInstanceInput struct {
	DeploymentCode string
	BusinessKey    string
	Name           string
	StarterID      string
	StarterName    string
	Variables      map[string]any
}

// ApproveTaskInput 任务通过入参。
type ApproveTaskInput struct {
	TaskID        int64
	OperatorID    string
	OperatorName  string
	OperatorRoles []string
	Comment       string
	Variables     map[string]any
}

// RejectTaskInput 任务驳回入参。
type RejectTaskInput struct {
	TaskID        int64
	OperatorID    string
	OperatorName  string
	OperatorRoles []string
	Comment       string
	Variables     map[string]any
}

// ClaimTaskInput 任务认领入参。
type ClaimTaskInput struct {
	TaskID        int64
	OperatorID    string
	OperatorName  string
	OperatorRoles []string
}

// ListTodoTasksInput 待办查询入参。
type ListTodoTasksInput struct {
	UserID string
	Roles  []string
}

// CanTransitTaskStatus 校验任务状态迁移是否合法。
func CanTransitTaskStatus(from string, to string) bool {
	if from != constants.TaskStatusPending {
		return false
	}
	return to == constants.TaskStatusApproved || to == constants.TaskStatusRejected || to == constants.TaskStatusCanceled
}

// CanTransitInstanceNodeStatus 校验实例节点状态迁移是否合法。
func CanTransitInstanceNodeStatus(from string, to string) bool {
	switch from {
	case constants.InstanceNodeStatusPending:
		return to == constants.InstanceNodeStatusActive || to == constants.InstanceNodeStatusCancel
	case constants.InstanceNodeStatusActive:
		return to == constants.InstanceNodeStatusDone || to == constants.InstanceNodeStatusReject || to == constants.InstanceNodeStatusCancel
	default:
		return false
	}
}

// CanTransitInstanceStatus 校验实例状态迁移是否合法。
func CanTransitInstanceStatus(from string, to string) bool {
	if from != constants.InstanceStatusRunning {
		return false
	}
	return to == constants.InstanceStatusCompleted || to == constants.InstanceStatusRejected || to == constants.InstanceStatusRevoked
}
