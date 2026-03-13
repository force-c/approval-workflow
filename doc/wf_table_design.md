# 审批流表结构设计

## 设计原则

- 表统一以 `wf_` 开头
- `re` 表示流程模型定义数据
- `ru` 表示实时运行数据
- `hi` 表示永久历史数据
- 所有业务表统一增加 `tenant_id varchar(64) not null`
- 流程实例发起时固定绑定一个 `proc_def_id`
- 流程结束时，将该实例相关的运行时数据从 `wf_ru_*` 迁移到 `wf_hi_*`
- 业务服务运行时，租户解析顺序为：`context` 显式租户 -> 服务默认租户 -> 返回错误

## 表分层

### 定义模型表 `wf_re_*`

| 表名 | 用途 |
| --- | --- |
| `wf_re_deployment` | 流程部署主表，保存流程身份和当前生效定义指针 |
| `wf_re_proc_def` | 流程定义表，保存不可变定义 |
| `wf_re_node` | 某个版本下的节点定义 |
| `wf_re_edge` | 某个版本下的连线定义 |

### 运行时表 `wf_ru_*`

| 表名 | 用途 |
| --- | --- |
| `wf_ru_instance` | 运行中的流程实例 |
| `wf_ru_instance_node` | 运行中的实例节点访问记录 |
| `wf_ru_task` | 运行中的任务记录，包含当前待办和本实例内已完成任务 |
| `wf_ru_transition` | 运行中的流转轨迹 |

### 历史表 `wf_hi_*`

| 表名 | 用途 |
| --- | --- |
| `wf_hi_instance` | 已结束的流程实例 |
| `wf_hi_instance_node` | 已结束实例的节点历史 |
| `wf_hi_task` | 已结束实例的任务历史 |
| `wf_hi_transition` | 已结束实例的流转轨迹 |

## 定义模型表

### `wf_re_deployment`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID，和 `code` 组成租户内唯一约束 |
| `code` | `varchar(64)` | 流程编码，唯一 |
| `name` | `varchar(128)` | 流程名称 |
| `category` | `varchar(64)` | 流程分类 |
| `status` | `varchar(16)` | 定义状态：`draft` / `active` / `disabled` |
| `current_proc_def_id` | `bigint` | 当前生效定义 ID，关联 `wf_re_proc_def.id` |
| `remark` | `text` | 备注 |
| `created_by` | `varchar(64)` | 创建人 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_by` | `varchar(64)` | 更新人 |
| `updated_at` | `timestamptz` | 更新时间 |

### `wf_re_proc_def`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `deployment_id` | `bigint` | 关联 `wf_re_deployment.id` |
| `rev` | `int` | 定义版本号，按部署递增 |
| `status` | `varchar(16)` | 版本状态：`active` / `inactive` |
| `schema_json` | `jsonb` | 流程定义版本快照，包含节点集合、连线集合和可选 `meta` 信息 |
| `published_by` | `varchar(64)` | 发布人 |
| `published_at` | `timestamptz` | 发布时间 |
| `created_by` | `varchar(64)` | 创建人 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_by` | `varchar(64)` | 更新人 |
| `updated_at` | `timestamptz` | 更新时间 |

### `wf_re_node`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `deployment_id` | `bigint` | 关联 `wf_re_deployment.id` |
| `proc_def_id` | `bigint` | 关联 `wf_re_proc_def.id` |
| `node_code` | `varchar(64)` | 节点编码，同版本内唯一 |
| `node_name` | `varchar(128)` | 节点名称 |
| `node_type` | `varchar(24)` | `start` / `user_task` / `exclusive_gateway` / `parallel_gateway` / `end` |
| `gateway_mode` | `varchar(16)` | `none` / `split` / `join` |
| `assignee_type` | `varchar(24)` | `none` / `user_id` / `role_id` / `var` |
| `assignee_value` | `text` | 审批人配置值 |
| `allow_free_reject` | `boolean` | 是否允许自由驳回 |
| `node_config` | `jsonb` | 扩展配置，例如 `assignment_mode` |
| `sort_no` | `int` | 排序号 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

`node_config.assignment_mode` 说明：

- `snapshot`：进入节点时解析实际审批人并固化任务
- `dynamic`：仅记录候选角色，待办查询时动态匹配
- 未配置时默认 `snapshot`

### `wf_re_edge`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `deployment_id` | `bigint` | 关联 `wf_re_deployment.id` |
| `proc_def_id` | `bigint` | 关联 `wf_re_proc_def.id` |
| `from_node_code` | `varchar(64)` | 来源节点编码 |
| `to_node_code` | `varchar(64)` | 目标节点编码 |
| `edge_type` | `varchar(16)` | `normal` / `condition` |
| `condition_expr` | `text` | 条件表达式 |
| `priority` | `int` | 排他路由优先级 |
| `edge_name` | `varchar(128)` | 连线名称 |
| `created_at` | `timestamptz` | 创建时间 |

## 运行时表

### `wf_ru_instance`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `deployment_id` | `bigint` | 关联 `wf_re_deployment.id` |
| `proc_def_id` | `bigint` | 关联 `wf_re_proc_def.id` |
| `proc_def_code` | `varchar(64)` | 冗余定义编码 |
| `proc_def_name` | `varchar(128)` | 冗余定义名称 |
| `proc_def_rev` | `int` | 冗余定义版本号 |
| `business_key` | `varchar(128)` | 业务主键 |
| `name` | `varchar(256)` | 实例名称 |
| `starter_id` | `varchar(64)` | 发起人 ID |
| `starter_name` | `varchar(128)` | 发起人名称 |
| `status` | `varchar(24)` | 实例状态，运行中固定为 `running` |
| `current_node_codes` | `jsonb` | 当前活跃节点集合 |
| `variables` | `jsonb` | 实例级变量 |
| `started_at` | `timestamptz` | 启动时间 |
| `ended_at` | `timestamptz` | 结束时间，结束前为空 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

### `wf_ru_instance_node`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `instance_id` | `bigint` | 关联 `wf_ru_instance.id` |
| `proc_def_id` | `bigint` | 关联 `wf_re_proc_def.id` |
| `node_code` | `varchar(64)` | 节点编码 |
| `node_name` | `varchar(128)` | 节点名称 |
| `node_type` | `varchar(24)` | 节点类型 |
| `from_node_code` | `varchar(64)` | 本次进入来源节点 |
| `status` | `varchar(24)` | `pending` / `active` / `completed` / `rejected` / `canceled` |
| `node_variables` | `jsonb` | 节点级变量 |
| `token_no` | `varchar(64)` | 并行令牌 |
| `batch_no` | `varchar(64)` | 批次号 |
| `activated_at` | `timestamptz` | 激活时间 |
| `finished_at` | `timestamptz` | 完成时间 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

说明：

- 一个实例节点在驳回后可以重复进入多次
- `wf_ru_instance.variables` 放跨节点共享变量
- `wf_ru_instance_node.node_variables` 放节点本次处理上下文

### `wf_ru_task`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `instance_id` | `bigint` | 关联 `wf_ru_instance.id` |
| `instance_node_id` | `bigint` | 关联 `wf_ru_instance_node.id` |
| `proc_def_id` | `bigint` | 关联 `wf_re_proc_def.id` |
| `node_code` | `varchar(64)` | 节点编码 |
| `node_name` | `varchar(128)` | 节点名称 |
| `task_name` | `varchar(128)` | 任务名称 |
| `assignment_mode` | `varchar(24)` | `snapshot` / `dynamic` |
| `assignee_id` | `varchar(64)` | 快照模式下的处理人 ID |
| `assignee_name` | `varchar(128)` | 处理人名称 |
| `candidate_roles` | `jsonb` | 动态模式下的候选角色集合 |
| `task_status` | `varchar(24)` | `pending` / `approved` / `rejected` / `canceled` |
| `action_type` | `varchar(24)` | 最终动作 |
| `comment` | `text` | 审批意见 |
| `from_node_code` | `varchar(64)` | 生成任务时的来源节点 |
| `batch_no` | `varchar(64)` | 任务批次号 |
| `is_active` | `boolean` | 是否当前有效待办 |
| `rev` | `bigint` | 任务修订号，用于乐观锁控制 |
| `claimed_at` | `timestamptz` | 共享待办认领时间 |
| `finished_at` | `timestamptz` | 完成时间 |
| `created_at` | `timestamptz` | 创建时间 |
| `updated_at` | `timestamptz` | 更新时间 |

说明：

- `wf_ru_task` 既服务待办查询，也保留该运行中实例已完成任务
- 流程结束前，相关任务都留在 `wf_ru_task`
- 流程结束后，统一迁移到 `wf_hi_task`
- `snapshot` 模式下 `assignee_id` 必填，`candidate_roles` 为空
- `dynamic` 模式下 `candidate_roles` 必填，`assignee_id` 可为空
- 共享待办认领后，`assignee_id` 写入认领人，`claimed_at` 记录认领时间

### `wf_ru_transition`

| 属性 | 类型 | 说明 |
| --- | --- | --- |
| `id` | `bigserial` | 主键 |
| `tenant_id` | `varchar(64)` | 租户 ID |
| `instance_id` | `bigint` | 关联 `wf_ru_instance.id` |
| `instance_node_id` | `bigint` | 关联 `wf_ru_instance_node.id` |
| `task_id` | `bigint` | 关联 `wf_ru_task.id`，可空 |
| `transition_type` | `varchar(24)` | `start` / `approve` / `reject` / `free_reject` / `auto_forward` |
| `from_node_code` | `varchar(64)` | 来源节点编码 |
| `to_node_code` | `varchar(64)` | 目标节点编码 |
| `operator_id` | `varchar(64)` | 操作人 ID |
| `operator_name` | `varchar(128)` | 操作人名称 |
| `comment` | `text` | 操作意见 |
| `variables_snapshot` | `jsonb` | 流转时变量快照 |
| `created_at` | `timestamptz` | 发生时间 |

## 历史表

历史表字段与运行时表基本一致，增加 `archived_at`。

### `wf_hi_instance`

- 保存结束实例
- 字段与 `wf_ru_instance` 一致，额外增加 `archived_at`

### `wf_hi_instance_node`

- 保存结束实例的全部节点访问记录
- 字段与 `wf_ru_instance_node` 一致，额外增加 `archived_at`

### `wf_hi_task`

- 保存结束实例的全部任务记录
- 字段与 `wf_ru_task` 一致，额外增加 `archived_at`

### `wf_hi_transition`

- 保存结束实例的全部流转轨迹
- 字段与 `wf_ru_transition` 一致，额外增加 `archived_at`

## 数据迁移规则

流程结束时，在同一事务内执行：

1. 更新 `wf_ru_instance.status` 为结束态，并写入 `ended_at`
2. 读取该实例对应的 `wf_ru_instance_node`、`wf_ru_task`、`wf_ru_transition`
3. 分别写入 `wf_hi_instance`、`wf_hi_instance_node`、`wf_hi_task`、`wf_hi_transition`
4. 删除该实例在 `wf_ru_*` 表中的全部记录

## 多租户约定

- 业务服务接口统一从 `context` 中读取当前 `tenant_id`
- 正常业务写入和查询默认都带租户过滤
- 平台只读管理查询可通过租户作用域选择：
  - `Current`：当前上下文租户
  - `Many`：指定一个或多个租户
  - `All`：忽略租户过滤
- `All` 仅建议用于管理查询，不用于业务写操作

## 索引建议

- `wf_re_deployment(tenant_id, code)` 唯一
- `wf_re_proc_def(tenant_id, deployment_id, rev)` 唯一
- `wf_re_node(tenant_id, proc_def_id, node_code)` 唯一
- `wf_re_edge(proc_def_id, from_node_code)` 建索引
- `wf_re_edge(tenant_id, proc_def_id, from_node_code)` 更适合多租户查询
- `wf_ru_instance(starter_id, status)` 建索引
- `wf_ru_instance(tenant_id, starter_id, status)` 更适合多租户查询
- `wf_ru_task(assignment_mode, assignee_id, task_status, is_active)` 建索引
- `wf_ru_task(tenant_id, assignment_mode, assignee_id, task_status, is_active)` 更适合多租户查询
- `wf_ru_transition(instance_id, created_at)` 建索引
- `wf_ru_transition(tenant_id, instance_id, created_at)` 更适合多租户查询
- `wf_hi_task(instance_id)` 建索引
- `wf_hi_task(tenant_id, instance_id)` 更适合多租户查询
- `wf_hi_task(assignment_mode, assignee_id, finished_at)` 建索引
- `wf_hi_task(tenant_id, assignment_mode, assignee_id, finished_at)` 更适合多租户查询
- `wf_hi_transition(instance_id, created_at)` 建索引
- `wf_hi_transition(tenant_id, instance_id, created_at)` 更适合多租户查询
