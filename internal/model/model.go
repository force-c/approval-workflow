package model

import (
	"time"

	"github.com/force-gc/approval-workflow/internal/constants"
)

// Def 对应流程定义主表 `wf_def`。
type Def struct {
	ID               int64     `gorm:"column:id;primaryKey;autoIncrement"`           // 主键
	Code             string    `gorm:"column:code;size:64;not null;uniqueIndex"`     // 流程编码
	Name             string    `gorm:"column:name;size:128;not null"`                // 流程名称
	Category         string    `gorm:"column:category;size:64"`                      // 流程分类
	Status           string    `gorm:"column:status;size:16;not null"`               // 定义状态
	CurrentVersion   int       `gorm:"column:current_version;not null;default:0"`    // 当前生效版本号
	CurrentVersionID int64     `gorm:"column:current_version_id;not null;default:0"` // 当前生效版本 ID
	Remark           string    `gorm:"column:remark;type:text"`                      // 备注
	CreatedBy        string    `gorm:"column:created_by;size:64;not null"`           // 创建人
	CreatedAt        time.Time `gorm:"column:created_at;autoCreateTime"`             // 创建时间
	UpdatedBy        string    `gorm:"column:updated_by;size:64;not null"`           // 更新人
	UpdatedAt        time.Time `gorm:"column:updated_at;autoUpdateTime"`             // 更新时间
}

func (Def) TableName() string { return "wf_def" }

// DefVersion 对应流程版本表 `wf_def_version`。
type DefVersion struct {
	ID          int64          `gorm:"column:id;primaryKey;autoIncrement"`                             // 主键
	DefID       int64          `gorm:"column:def_id;not null;index;uniqueIndex:uk_def_ver,priority:1"` // 流程定义 ID
	VersionNo   int            `gorm:"column:version_no;not null;uniqueIndex:uk_def_ver,priority:2"`   // 版本号
	Status      string         `gorm:"column:status;size:16;not null"`                                 // 版本状态
	SchemaJSON  map[string]any `gorm:"column:schema_json;serializer:json"`                             // 定义快照
	PublishedBy string         `gorm:"column:published_by;size:64"`                                    // 发布人
	PublishedAt *time.Time     `gorm:"column:published_at"`                                            // 发布时间
	CreatedBy   string         `gorm:"column:created_by;size:64;not null"`                             // 创建人
	CreatedAt   time.Time      `gorm:"column:created_at;autoCreateTime"`                               // 创建时间
	UpdatedBy   string         `gorm:"column:updated_by;size:64;not null"`                             // 更新人
	UpdatedAt   time.Time      `gorm:"column:updated_at;autoUpdateTime"`                               // 更新时间
	DefCode     string         `gorm:"-"`                                                              // 运行期冗余定义编码
	DefName     string         `gorm:"-"`                                                              // 运行期冗余定义名称
	Nodes       []Node         `gorm:"-"`                                                              // 版本下节点集合
	Edges       []Edge         `gorm:"-"`                                                              // 版本下连线集合
}

func (DefVersion) TableName() string { return "wf_def_version" }

// Node 对应节点定义表 `wf_node`。
type Node struct {
	ID              int64          `gorm:"column:id;primaryKey;autoIncrement"`                                           // 主键
	DefVersionID    int64          `gorm:"column:def_version_id;not null;index;uniqueIndex:uk_node_ver_code,priority:1"` // 版本 ID
	NodeCode        string         `gorm:"column:node_code;size:64;not null;uniqueIndex:uk_node_ver_code,priority:2"`    // 节点编码
	NodeName        string         `gorm:"column:node_name;size:128;not null"`                                           // 节点名称
	NodeType        string         `gorm:"column:node_type;size:24;not null"`                                            // 节点类型
	GatewayMode     string         `gorm:"column:gateway_mode;size:16;not null"`                                         // 网关模式
	AssigneeType    string         `gorm:"column:assignee_type;size:24;not null"`                                        // 审批人类型
	AssigneeValue   string         `gorm:"column:assignee_value;type:text"`                                              // 审批人配置值
	AllowFreeReject bool           `gorm:"column:allow_free_reject;not null;default:false"`                              // 是否允许自由驳回
	NodeConfig      map[string]any `gorm:"column:node_config;serializer:json"`                                           // 节点扩展配置
	SortNo          int            `gorm:"column:sort_no;not null;default:0"`                                            // 排序号
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime"`                                             // 创建时间
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime"`                                             // 更新时间
}

func (Node) TableName() string { return "wf_node" }

// Edge 对应连线定义表 `wf_edge`。
type Edge struct {
	ID            int64     `gorm:"column:id;primaryKey;autoIncrement"`           // 主键
	DefVersionID  int64     `gorm:"column:def_version_id;not null;index"`         // 版本 ID
	FromNodeCode  string    `gorm:"column:from_node_code;size:64;not null;index"` // 来源节点编码
	ToNodeCode    string    `gorm:"column:to_node_code;size:64;not null"`         // 目标节点编码
	EdgeType      string    `gorm:"column:edge_type;size:16;not null"`            // 连线类型
	ConditionExpr string    `gorm:"column:condition_expr;type:text"`              // 条件表达式
	Priority      int       `gorm:"column:priority;not null;default:0"`           // 优先级
	EdgeName      string    `gorm:"column:edge_name;size:128"`                    // 连线名称
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`             // 创建时间
}

func (Edge) TableName() string { return "wf_edge" }

// Instance 对应流程实例表 `wf_instance`。
type Instance struct {
	ID               int64          `gorm:"column:id;primaryKey;autoIncrement"`        // 主键
	DefID            int64          `gorm:"column:def_id;not null;index"`              // 定义 ID
	DefVersionID     int64          `gorm:"column:def_version_id;not null;index"`      // 版本 ID
	DefCode          string         `gorm:"column:def_code;size:64;not null;index"`    // 冗余定义编码
	DefName          string         `gorm:"column:def_name;size:128;not null"`         // 冗余定义名称
	VersionNo        int            `gorm:"column:version_no;not null"`                // 冗余版本号
	BusinessKey      string         `gorm:"column:business_key;size:128;index"`        // 业务主键
	Title            string         `gorm:"column:title;size:256;not null"`            // 实例标题
	StarterID        string         `gorm:"column:starter_id;size:64;not null;index"`  // 发起人 ID
	StarterName      string         `gorm:"column:starter_name;size:128"`              // 发起人名称
	Status           string         `gorm:"column:status;size:24;not null;index"`      // 实例状态
	CurrentNodeCodes []string       `gorm:"column:current_node_codes;serializer:json"` // 当前活跃节点
	Variables        map[string]any `gorm:"column:variables;serializer:json"`          // 实例级变量
	StartedAt        time.Time      `gorm:"column:started_at;not null"`                // 启动时间
	EndedAt          *time.Time     `gorm:"column:ended_at"`                           // 结束时间
	CreatedAt        time.Time      `gorm:"column:created_at;autoCreateTime"`          // 创建时间
	UpdatedAt        time.Time      `gorm:"column:updated_at;autoUpdateTime"`          // 更新时间
}

func (Instance) TableName() string { return "wf_instance" }

// InstanceNode 对应实例节点访问表 `wf_instance_node`。
type InstanceNode struct {
	ID            int64          `gorm:"column:id;primaryKey;autoIncrement"`    // 主键
	InstanceID    int64          `gorm:"column:instance_id;not null;index"`     // 实例 ID
	DefVersionID  int64          `gorm:"column:def_version_id;not null;index"`  // 版本 ID
	NodeCode      string         `gorm:"column:node_code;size:64;not null"`     // 节点编码
	NodeName      string         `gorm:"column:node_name;size:128;not null"`    // 节点名称
	NodeType      string         `gorm:"column:node_type;size:24;not null"`     // 节点类型
	FromNodeCode  string         `gorm:"column:from_node_code;size:64"`         // 进入来源节点
	Status        string         `gorm:"column:status;size:24;not null;index"`  // 节点运行状态
	NodeVariables map[string]any `gorm:"column:node_variables;serializer:json"` // 节点级变量
	TokenNo       string         `gorm:"column:token_no;size:64"`               // 并行令牌
	BatchNo       string         `gorm:"column:batch_no;size:64"`               // 批次号
	ActivatedAt   *time.Time     `gorm:"column:activated_at"`                   // 激活时间
	FinishedAt    *time.Time     `gorm:"column:finished_at"`                    // 完成时间
	CreatedAt     time.Time      `gorm:"column:created_at;autoCreateTime"`      // 创建时间
	UpdatedAt     time.Time      `gorm:"column:updated_at;autoUpdateTime"`      // 更新时间
}

func (InstanceNode) TableName() string { return "wf_instance_node" }

// Task 对应待办任务表 `wf_task`。
type Task struct {
	ID             int64      `gorm:"column:id;primaryKey;autoIncrement"`                                    // 主键
	InstanceID     int64      `gorm:"column:instance_id;not null;index"`                                     // 实例 ID
	InstanceNodeID int64      `gorm:"column:instance_node_id;not null;index"`                                // 实例节点 ID
	DefVersionID   int64      `gorm:"column:def_version_id;not null;index"`                                  // 版本 ID
	NodeCode       string     `gorm:"column:node_code;size:64;not null"`                                     // 节点编码
	NodeName       string     `gorm:"column:node_name;size:128;not null"`                                    // 节点名称
	TaskName       string     `gorm:"column:task_name;size:128;not null"`                                    // 任务名称
	AssigneeID     string     `gorm:"column:assignee_id;size:64;not null;index:idx_task_todo,priority:1"`    // 处理人 ID
	AssigneeName   string     `gorm:"column:assignee_name;size:128"`                                         // 处理人名称
	TaskStatus     string     `gorm:"column:task_status;size:24;not null;index:idx_task_todo,priority:2"`    // 任务状态
	ActionType     string     `gorm:"column:action_type;size:24"`                                            // 最终动作
	Comment        string     `gorm:"column:comment;type:text"`                                              // 审批意见
	FromNodeCode   string     `gorm:"column:from_node_code;size:64"`                                         // 来源节点编码
	BatchNo        string     `gorm:"column:batch_no;size:64"`                                               // 批次号
	IsActive       bool       `gorm:"column:is_active;not null;default:true;index:idx_task_todo,priority:3"` // 是否有效待办
	FinishedAt     *time.Time `gorm:"column:finished_at"`                                                    // 完成时间
	CreatedAt      time.Time  `gorm:"column:created_at;autoCreateTime"`                                      // 创建时间
	UpdatedAt      time.Time  `gorm:"column:updated_at;autoUpdateTime"`                                      // 更新时间
}

func (Task) TableName() string { return "wf_task" }

// Transition 对应流转轨迹表 `wf_transition`。
type Transition struct {
	ID                int64          `gorm:"column:id;primaryKey;autoIncrement"`                                    // 主键
	InstanceID        int64          `gorm:"column:instance_id;not null;index:idx_transition_time,priority:1"`      // 实例 ID
	InstanceNodeID    int64          `gorm:"column:instance_node_id;not null"`                                      // 实例节点 ID
	TaskID            int64          `gorm:"column:task_id"`                                                        // 关联任务 ID
	TransitionType    string         `gorm:"column:transition_type;size:24;not null"`                               // 流转类型
	FromNodeCode      string         `gorm:"column:from_node_code;size:64"`                                         // 来源节点编码
	ToNodeCode        string         `gorm:"column:to_node_code;size:64"`                                           // 目标节点编码
	OperatorID        string         `gorm:"column:operator_id;size:64"`                                            // 操作人 ID
	OperatorName      string         `gorm:"column:operator_name;size:128"`                                         // 操作人名称
	Comment           string         `gorm:"column:comment;type:text"`                                              // 操作意见
	VariablesSnapshot map[string]any `gorm:"column:variables_snapshot;serializer:json"`                             // 变量快照
	CreatedAt         time.Time      `gorm:"column:created_at;autoCreateTime;index:idx_transition_time,priority:2"` // 发生时间
}

func (Transition) TableName() string { return "wf_transition" }

// TaskHistory 对应已办历史表 `wf_task_his`。
type TaskHistory struct {
	ID                        int64          `gorm:"column:id;primaryKey;autoIncrement"`                                              // 主键
	TaskID                    int64          `gorm:"column:task_id;not null;index"`                                                   // 原任务 ID
	InstanceID                int64          `gorm:"column:instance_id;not null;index"`                                               // 实例 ID
	InstanceNodeID            int64          `gorm:"column:instance_node_id;not null"`                                                // 实例节点 ID
	DefVersionID              int64          `gorm:"column:def_version_id;not null"`                                                  // 版本 ID
	NodeCode                  string         `gorm:"column:node_code;size:64;not null"`                                               // 节点编码
	NodeName                  string         `gorm:"column:node_name;size:128;not null"`                                              // 节点名称
	TaskName                  string         `gorm:"column:task_name;size:128;not null"`                                              // 任务名称
	AssigneeID                string         `gorm:"column:assignee_id;size:64;not null;index:idx_task_his_assignee_time,priority:1"` // 处理人 ID
	AssigneeName              string         `gorm:"column:assignee_name;size:128"`                                                   // 处理人名称
	TaskStatus                string         `gorm:"column:task_status;size:24;not null"`                                             // 任务状态
	ActionType                string         `gorm:"column:action_type;size:24;not null"`                                             // 最终动作
	Comment                   string         `gorm:"column:comment;type:text"`                                                        // 审批意见
	FromNodeCode              string         `gorm:"column:from_node_code;size:64"`                                                   // 来源节点编码
	BatchNo                   string         `gorm:"column:batch_no;size:64"`                                                         // 批次号
	NodeVariablesSnapshot     map[string]any `gorm:"column:node_variables_snapshot;serializer:json"`                                  // 节点变量快照
	InstanceVariablesSnapshot map[string]any `gorm:"column:instance_variables_snapshot;serializer:json"`                              // 实例变量快照
	CreatedAt                 time.Time      `gorm:"column:created_at;autoCreateTime"`                                                // 创建时间
	FinishedAt                *time.Time     `gorm:"column:finished_at;index:idx_task_his_assignee_time,priority:2"`                  // 完成时间
	ArchivedAt                *time.Time     `gorm:"column:archived_at"`                                                              // 归档时间
}

func (TaskHistory) TableName() string { return "wf_task_his" }

// InstanceDetail 聚合实例当前详情和轨迹信息。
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
	DefCode     string
	Nodes       []Node
	Edges       []Edge
	SchemaJSON  map[string]any
	PublishedBy string
}

// StartInstanceInput 发起流程实例入参。
type StartInstanceInput struct {
	DefCode     string
	BusinessKey string
	Title       string
	StarterID   string
	StarterName string
	Variables   map[string]any
}

// ApproveTaskInput 任务通过入参。
type ApproveTaskInput struct {
	TaskID       int64
	OperatorID   string
	OperatorName string
	Comment      string
	Variables    map[string]any
}

// RejectTaskInput 任务驳回入参。
type RejectTaskInput struct {
	TaskID       int64
	OperatorID   string
	OperatorName string
	Comment      string
	Variables    map[string]any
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
