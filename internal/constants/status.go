package constants

const (
	// DefStatusDraft 表示流程定义处于草稿态。
	DefStatusDraft = "draft"
	// DefStatusActive 表示流程定义处于启用态。
	DefStatusActive = "active"
	// DefStatusDisabled 表示流程定义已禁用。
	DefStatusDisabled = "disabled"
	// DefStatusInactive 表示旧版本定义已停用。
	DefStatusInactive = "inactive"
)

const (
	// NodeTypeStart 表示开始节点。
	NodeTypeStart = "start"
	// NodeTypeUserTask 表示人工任务节点。
	NodeTypeUserTask = "user_task"
	// NodeTypeExclusiveGateway 表示排他网关节点。
	NodeTypeExclusiveGateway = "exclusive_gateway"
	// NodeTypeParallelGateway 表示并行网关节点。
	NodeTypeParallelGateway = "parallel_gateway"
	// NodeTypeEnd 表示结束节点。
	NodeTypeEnd = "end"

	// GatewayModeNone 表示当前节点不是网关模式。
	GatewayModeNone = "none"
	// GatewayModeSplit 表示网关执行分叉。
	GatewayModeSplit = "split"
	// GatewayModeJoin 表示网关执行汇聚。
	GatewayModeJoin = "join"

	// AssigneeTypeNone 表示无处理人配置。
	AssigneeTypeNone = "none"
	// AssigneeTypeUserID 表示按固定用户 ID 指派处理人。
	AssigneeTypeUserID = "user_id"
	// AssigneeTypeRoleID 表示按角色 ID 指派处理人。
	AssigneeTypeRoleID = "role_id"
	// AssigneeTypeRoleName 表示按角色名称指派处理人。
	AssigneeTypeRoleName = "role_name"
	// AssigneeTypeVariable 表示从流程变量中解析处理人。
	AssigneeTypeVariable = "var"
	// AssignmentModeSnapshot 表示进入节点时解析出实际审批人快照。
	AssignmentModeSnapshot = "snapshot"
	// AssignmentModeDynamic 表示仅记录候选角色，待办查询时再动态匹配。
	AssignmentModeDynamic = "dynamic"

	// InstanceStatusRunning 表示流程实例运行中。
	InstanceStatusRunning = "running"
	// InstanceStatusCompleted 表示流程实例已完成。
	InstanceStatusCompleted = "completed"
	// InstanceStatusRejected 表示流程实例以驳回态结束。
	InstanceStatusRejected = "rejected"
	// InstanceStatusRevoked 表示流程实例已撤销。
	InstanceStatusRevoked = "revoked"

	// InstanceNodeStatusPending 表示实例节点待激活。
	InstanceNodeStatusPending = "pending"
	// InstanceNodeStatusActive 表示实例节点处理中。
	InstanceNodeStatusActive = "active"
	// InstanceNodeStatusDone 表示实例节点已完成。
	InstanceNodeStatusDone = "completed"
	// InstanceNodeStatusReject 表示实例节点被驳回。
	InstanceNodeStatusReject = "rejected"
	// InstanceNodeStatusCancel 表示实例节点已取消。
	InstanceNodeStatusCancel = "canceled"

	// TaskStatusPending 表示任务待处理。
	TaskStatusPending = "pending"
	// TaskStatusApproved 表示任务已通过。
	TaskStatusApproved = "approved"
	// TaskStatusRejected 表示任务已驳回。
	TaskStatusRejected = "rejected"
	// TaskStatusCanceled 表示任务已取消。
	TaskStatusCanceled = "canceled"

	// TransitionTypeStart 表示实例发起流转。
	TransitionTypeStart = "start"
	// TransitionTypeApprove 表示任务通过流转。
	TransitionTypeApprove = "approve"
	// TransitionTypeReject 表示任务驳回流转。
	TransitionTypeReject = "reject"
	// TransitionTypeFreeReject 表示自由驳回流转。
	TransitionTypeFreeReject = "free_reject"
	// TransitionTypeAutoForward 表示系统自动推进流转。
	TransitionTypeAutoForward = "auto_forward"
)
