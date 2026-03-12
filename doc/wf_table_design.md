# 审批流表结构设计

## 设计范围

本设计面向一个基于 `Node + Edge` 编排模型的轻量审批流引擎，不依赖 BPMN，支持以下能力：

- 流程定义与版本管理
- 用户发起流程
- 管理员查看待办审批
- 查看历史审批记录
- 节点级变量
- 排他网关
- 并行网关
- 自由驳回
- 流程修改后不影响已运行实例

## 命名约定

- 表前缀统一为 `wf_`
- 状态、类型等字段统一存英文编码，备注中说明中文含义
- 流程实例必须绑定固定版本，保证历史实例运行逻辑不被后续改动影响
- 文档中的 `definition` 可简写为 `def`

## `wf_def`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `code` | `varchar(64)` | 流程编码，唯一，例如 `leave_apply` |
| `name` | `varchar(128)` | 流程名称 |
| `category` | `varchar(64)` | 流程分类，可空 |
| `status` | `varchar(16)` | 流程状态：`draft`=草稿，`active`=启用，`disabled`=禁用 |
| `current_version` | `int` | 当前生效版本号 |
| `current_version_id` | `bigint` | 当前生效版本 ID，关联 `wf_def_version.id` |
| `remark` | `text` | 备注 |
| `created_by` | `varchar(64)` | 创建人用户 ID |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_by` | `varchar(64)` | 更新人用户 ID |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 存储流程模板主记录
- 保存当前激活版本指针
- 将流程主身份与具体版本内容分离

## `wf_def_version`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `def_id` | `bigint` | 关联 `wf_def.id` |
| `version_no` | `int` | 版本号，递增 |
| `status` | `varchar(16)` | 版本状态：`draft`=草稿，`active`=已发布，`inactive`=停用 |
| `schema_json` | `jsonb` | 可选，保存完整的节点与边定义快照 |
| `published_by` | `varchar(64)` | 发布人用户 ID |
| `published_at` | `timestamptz` | 发布时间 |
| `created_by` | `varchar(64)` | 创建人用户 ID |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_by` | `varchar(64)` | 更新人用户 ID |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 保存某一个不可变的流程定义版本
- 保证流程修改后，老实例仍按老版本执行
- 为发布、回滚、版本审计提供基础

## `wf_node`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `node_code` | `varchar(64)` | 节点编码，同一版本内唯一 |
| `node_name` | `varchar(128)` | 节点名称 |
| `node_type` | `varchar(24)` | 节点类型：`start`=开始节点，`user_task`=审批节点，`exclusive_gateway`=排他网关，`parallel_gateway`=并行网关，`end`=结束节点 |
| `gateway_mode` | `varchar(16)` | 网关模式：`none`=非网关，`split`=分叉，`join`=汇聚 |
| `assignee_type` | `varchar(24)` | 审批人类型：`none`=无处理人，`user_id`=固定用户ID，`role_id`=角色ID，`role_name`=角色名称，`var`=流程变量 |
| `assignee_value` | `text` | 审批人配置值，例如用户 ID `1001`、角色 ID `3`、角色名称 `主管`、变量 `$leader_user_id` |
| `allow_free_reject` | `boolean` | 是否允许当前节点执行自由驳回 |
| `node_config` | `jsonb` | 节点扩展配置，例如界面控制、超时策略、附加开关 |
| `sort_no` | `int` | 展示排序号 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 定义 easy-workflow 风格的流程节点
- 描述审批节点与网关节点
- 保存审批节点的处理人配置

## `wf_edge`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `from_node_code` | `varchar(64)` | 上游节点编码 |
| `to_node_code` | `varchar(64)` | 下游节点编码 |
| `edge_type` | `varchar(16)` | 边类型：`normal`=普通流转，`condition`=条件流转 |
| `condition_expr` | `text` | 条件表达式，排他网关使用，例如 `$days >= 3`、`$auth_type == 'admin'` |
| `priority` | `int` | 排他网关优先级，值越小越先匹配 |
| `edge_name` | `varchar(128)` | 连线名称，可空 |
| `created_at` | `timestamptz` | 创建时间 |

功能说明：

- 定义节点之间的流转关系
- 实现条件分支与有序匹配
- 为并行网关分叉提供多出口能力

## `wf_instance`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `def_id` | `bigint` | 关联 `wf_def.id` |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `def_code` | `varchar(64)` | 冗余流程编码，便于查询 |
| `def_name` | `varchar(128)` | 冗余流程名称，便于查询 |
| `version_no` | `int` | 冗余版本号 |
| `business_key` | `varchar(128)` | 业务主键，例如请假单 ID |
| `title` | `varchar(256)` | 流程实例标题 |
| `starter_id` | `varchar(64)` | 发起人用户 ID |
| `starter_name` | `varchar(128)` | 发起人名称，可空 |
| `status` | `varchar(24)` | 实例状态：`running`=运行中，`completed`=已完成，`rejected`=已驳回结束，`revoked`=已撤销 |
| `current_node_codes` | `jsonb` | 当前活跃节点编码数组，支持并行场景多个活跃节点 |
| `variables` | `jsonb` | 实例全局变量，例如表单字段、运行时变量 |
| `started_at` | `timestamptz` | 流程开始时间 |
| `ended_at` | `timestamptz` | 流程结束时间 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 存储一个运行中的流程实例
- 将实例固定绑定到具体流程版本
- 保存全局变量和当前活跃节点集合

## `wf_instance_node`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `instance_id` | `bigint` | 关联 `wf_instance.id` |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `node_code` | `varchar(64)` | 运行时节点编码 |
| `node_name` | `varchar(128)` | 运行时节点名称 |
| `node_type` | `varchar(24)` | 运行时节点类型：`start`=开始节点，`user_task`=审批节点，`exclusive_gateway`=排他网关，`parallel_gateway`=并行网关，`end`=结束节点 |
| `from_node_code` | `varchar(64)` | 本次进入当前节点时的实际来源节点 |
| `status` | `varchar(24)` | 节点运行状态：`pending`=待激活，`active`=处理中，`completed`=已完成，`rejected`=已驳回，`canceled`=已取消 |
| `node_variables` | `jsonb` | 当前节点运行时携带的节点级变量 |
| `token_no` | `varchar(64)` | 并行分支跟踪令牌 |
| `batch_no` | `varchar(64)` | 同一轮节点激活批次号 |
| `activated_at` | `timestamptz` | 激活时间 |
| `finished_at` | `timestamptz` | 完成时间 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 记录实例对某个节点的一次运行访问
- 支持因驳回、自由驳回导致的同节点多次进入
- 承载节点级变量和分支运行信息

变量使用建议：

- `wf_instance.variables` 放跨节点共享、影响路由或审批人的核心业务变量
- `wf_instance_node.node_variables` 放本节点本次处理的局部上下文、快照和中间结果

## `wf_task`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `instance_id` | `bigint` | 关联 `wf_instance.id` |
| `instance_node_id` | `bigint` | 关联 `wf_instance_node.id` |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `node_code` | `varchar(64)` | 任务所属节点编码 |
| `node_name` | `varchar(128)` | 任务所属节点名称 |
| `task_name` | `varchar(128)` | 任务显示名称 |
| `assignee_id` | `varchar(64)` | 当前处理人用户 ID |
| `assignee_name` | `varchar(128)` | 当前处理人名称 |
| `task_status` | `varchar(24)` | 任务状态：`pending`=待审批，`approved`=已通过，`rejected`=已驳回，`canceled`=已取消 |
| `action_type` | `varchar(24)` | 最终操作类型：`approve`=通过，`reject`=驳回，`free_reject`=自由驳回 |
| `comment` | `text` | 审批意见 |
| `from_node_code` | `varchar(64)` | 生成该任务时的实际来源节点 |
| `batch_no` | `varchar(64)` | 同一轮生成任务的批次号 |
| `is_active` | `boolean` | 是否为当前有效待办 |
| `finished_at` | `timestamptz` | 完成时间 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

功能说明：

- 保存当前待处理审批任务
- 支撑管理员与处理人的待办查询
- 与历史表配合完成审计和已办查询

## `wf_transition`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `instance_id` | `bigint` | 关联 `wf_instance.id` |
| `instance_node_id` | `bigint` | 关联 `wf_instance_node.id` |
| `task_id` | `bigint` | 关联 `wf_task.id`，可空 |
| `transition_type` | `varchar(24)` | 流转类型：`start`=发起，`approve`=通过，`reject`=驳回，`free_reject`=自由驳回，`auto_forward`=系统自动流转 |
| `from_node_code` | `varchar(64)` | 来源节点编码 |
| `to_node_code` | `varchar(64)` | 目标节点编码 |
| `operator_id` | `varchar(64)` | 操作人用户 ID |
| `operator_name` | `varchar(128)` | 操作人名称 |
| `comment` | `text` | 操作意见 |
| `variables_snapshot` | `jsonb` | 本次流转时的变量快照 |
| `created_at` | `timestamptz` | 流转时间 |

功能说明：

- 记录完整的流程轨迹
- 支持历史展示与审计查询
- 为自由驳回提供历史节点候选集合

## `wf_task_his`

| 属性 | 类型 | 备注 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `task_id` | `bigint` | 原任务 ID，来源 `wf_task.id` |
| `instance_id` | `bigint` | 关联 `wf_instance.id` |
| `instance_node_id` | `bigint` | 关联 `wf_instance_node.id` |
| `def_version_id` | `bigint` | 关联 `wf_def_version.id` |
| `node_code` | `varchar(64)` | 历史节点编码 |
| `node_name` | `varchar(128)` | 历史节点名称 |
| `task_name` | `varchar(128)` | 历史任务名称 |
| `assignee_id` | `varchar(64)` | 实际处理人用户 ID |
| `assignee_name` | `varchar(128)` | 实际处理人名称 |
| `task_status` | `varchar(24)` | 历史任务状态：`approved`=已通过，`rejected`=已驳回，`canceled`=已取消 |
| `action_type` | `varchar(24)` | 最终动作：`approve`=通过，`reject`=驳回，`free_reject`=自由驳回 |
| `comment` | `text` | 审批意见 |
| `from_node_code` | `varchar(64)` | 来源节点编码 |
| `batch_no` | `varchar(64)` | 任务批次号 |
| `node_variables_snapshot` | `jsonb` | 任务完成时的节点变量快照 |
| `instance_variables_snapshot` | `jsonb` | 任务完成时的实例变量快照 |
| `created_at` | `timestamptz` | 任务创建时间 |
| `finished_at` | `timestamptz` | 任务完成时间 |
| `archived_at` | `timestamptz` | 归档时间 |

功能说明：

- 保存已处理审批任务
- 支持历史审批、已办记录和审计查询
- 避免活跃待办与历史任务混查

## 可选表 `wf_instance_his`

如果后续结束实例数量较大，需要做物理归档，可以增加 `wf_instance_his`。第一版不是必需，因为 `wf_instance + wf_transition + wf_task_his` 已经足够支撑轻量审批流的历史查询。

## 表分层建议

### 定义数据

- `wf_def`
- `wf_def_version`
- `wf_node`
- `wf_edge`

### 实时运行数据

- `wf_instance`
- `wf_instance_node`
- `wf_task`

### 永久历史数据

- `wf_transition`
- `wf_task_his`
- `wf_instance_his`（可选）

补充说明：

- `wf_transition` 虽然会在运行中持续写入，但语义上属于永久审计历史
- `wf_task` 适合待办查询，不适合已办历史查询
- 已办和轨迹查询应以 `wf_task_his`、`wf_transition` 为主

## 推荐约束与索引

- `wf_def.code` 唯一
- `wf_def_version(def_id, version_no)` 唯一
- `wf_node(def_version_id, node_code)` 唯一
- `wf_edge(def_version_id, from_node_code)` 建索引
- `wf_instance(starter_id, status)` 建索引
- `wf_task(assignee_id, task_status, is_active)` 建索引
- `wf_transition(instance_id, created_at)` 建索引
- `wf_task_his(instance_id)` 建索引
- `wf_task_his(assignee_id, finished_at)` 建索引

## 状态编码汇总

### 流程定义

- `draft`：草稿
- `active`：启用/已发布
- `disabled`：禁用
- `inactive`：停用

### 流程实例

- `running`：运行中
- `completed`：已完成
- `rejected`：已驳回结束
- `revoked`：已撤销

### 运行时节点

- `pending`：待激活
- `active`：处理中
- `completed`：已完成
- `rejected`：已驳回
- `canceled`：已取消

### 任务

- `pending`：待审批
- `approved`：已通过
- `rejected`：已驳回
- `canceled`：已取消

### 流转动作

- `start`：发起
- `approve`：通过
- `reject`：驳回
- `free_reject`：自由驳回
- `auto_forward`：系统自动流转
