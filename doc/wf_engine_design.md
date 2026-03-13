# 审批流引擎设计说明

## 设计目标

构建一个基于 `Node + Edge` 的轻量流程引擎，支持审批场景为主，但不和“通过 / 驳回”动作本身耦合。  
引擎负责的是节点、连线、运行时状态和流转规则；审批只是 `user_task` 节点的一种使用方式。

## 术语约定

- `definition` 可简写为 `def`
- `wf_re_*` 表示流程定义模型
- `wf_ru_*` 表示运行时数据
- `wf_hi_*` 表示历史数据
- `tenant_id` 表示业务租户标识

## 核心模型

### 定义模型

- `wf_re_deployment`：一个逻辑流程部署
- `wf_re_proc_def`：某个不可变流程定义，`schema_json` 中保留该版本完整快照
- `wf_re_node`：版本下节点定义
- `wf_re_edge`：版本下连线定义

定义层职责：

- 表达流程图拓扑
- 固定某个版本的节点和边
- 保证实例始终绑定固定版本执行

### 运行时模型

- `wf_ru_instance`：运行中的实例
- `wf_ru_instance_node`：运行中的节点访问记录
- `wf_ru_task`：运行中的任务记录
- `wf_ru_transition`：运行中的流转轨迹

运行时层职责：

- 记录当前活跃节点
- 记录当前待办
- 记录运行中的轨迹
- 支撑驳回、并行、网关推进

### 历史模型

- `wf_hi_instance`：结束实例
- `wf_hi_instance_node`：结束实例的节点历史
- `wf_hi_task`：结束实例的任务历史
- `wf_hi_transition`：结束实例的流转轨迹

历史层职责：

- 支撑审计和已办查询
- 支撑结束实例的全量轨迹回放
- 与运行时数据物理分离

## 为什么保留 Edge

引擎保持 `Node + Edge` 结构，不采用“只保留节点”的简化方案。

原因：

- `edge` 显式表达拓扑关系
- 排他网关的条件和优先级天然挂在边上
- 并行分叉 / 汇聚需要显式多入多出关系
- 驳回和轨迹分析更容易解释
- 数据库层面更适合做合法性校验和流程设计器支持

## 运行时推进规则

## 多租户边界

引擎按两层服务边界提供多租户能力：

- `Service`
  - 面向业务系统
  - 强制使用当前租户
  - 所有读写优先使用 `context` 中的 `tenant_id`
  - 如果未显式传租户，但服务构造时配置了默认租户，则回退使用默认租户
  - 如果显式租户和默认租户都不存在，则直接返回错误，不执行任何处理
- `AdminService`
  - 面向平台运维或超管查询
  - 只提供只读能力
  - 支持 `Current / Many / All` 三种租户作用域
  - 当前已提供：
    - `GetInstanceDetail`
    - `ListDefs`
    - `ListProcDefs`
    - `ListInstanceTasks`
    - `ListInstanceTransitions`

约束：

- 业务写操作不支持忽略租户
- 跨租户能力只放在管理查询层
- 运行时和归档迁移都会保留原始 `tenant_id`

### 发起流程

1. 根据流程编码读取 `wf_re_deployment`
2. 找到当前激活定义 `wf_re_proc_def`
3. 加载该版本的 `wf_re_node` 和 `wf_re_edge`
4. 创建 `wf_ru_instance`
5. 激活开始节点，写入 `wf_ru_instance_node`
6. 写入 `wf_ru_transition(start)`
7. 根据节点类型自动推进或生成 `wf_ru_task`

补充：

- 当前租户优先从 `context` 读取
- 如果 `context` 中没有租户，并且服务配置了默认租户，则使用默认租户
- 如果两者都没有，则直接返回 `tenant is required`
- 新创建的 deployment / proc_def / instance / task / transition 都会带上同一个 `tenant_id`

### 审批通过

1. 校验 `wf_ru_task` 当前状态必须为 `pending`
2. 更新 `wf_ru_task` 为 `approved`
3. 更新当前 `wf_ru_instance_node` 为 `completed`
4. 写入 `wf_ru_transition(approve)`
5. 按定义图找到下游边
6. 激活下游节点，必要时生成新的 `wf_ru_task`
7. 更新 `wf_ru_instance.current_node_codes`

### 审批人分配模式

审批节点支持两种分配模式，由 `wf_re_node.node_config.assignment_mode` 控制：

- `snapshot`
- `dynamic`

默认值：

- 未配置时按 `snapshot` 处理

#### `snapshot`

语义：

- 节点进入时立即解析出实际审批人
- 任务固定写入 `assignee_id`
- 后续角色关系变化不会影响已生成待办

适用场景：

- 组长、主管、老板这类希望“到节点时锁定审批人”的审批
- 审计要求较强，不希望旧任务受组织关系变动影响

#### `dynamic`

语义：

- 节点进入时不展开具体审批人
- 任务只记录 `candidate_roles`
- 查询待办时再用“当前用户 + 当前角色集合”动态匹配

适用场景：

- 值班、共享池、运营台席
- 允许角色成员后补，后补成员也能看到既有待办

#### 与 `assignee_type` 的关系

- `user_id` / `var` 更适合 `snapshot`
- `role_id` 可同时支持 `snapshot` 和 `dynamic`

解释：

- `snapshot` 下，`role_id` 会先解析成具体用户再生成任务
- `dynamic` 下，`role_id` 直接落为候选角色标识

### 普通驳回

第一版规则：

- 普通驳回退回到当前节点的直接上游 `user_task`
- 不退回到网关节点

执行步骤：

1. 更新当前 `wf_ru_task` 为 `rejected`
2. 更新当前 `wf_ru_instance_node` 为 `rejected`
3. 写入 `wf_ru_transition(reject)`
4. 为目标回退节点重新写入 `wf_ru_instance_node`
5. 为目标节点重新生成 `wf_ru_task`
6. 更新 `wf_ru_instance.current_node_codes`

### 排他网关

1. 读取当前节点所有出边
2. 按 `priority` 升序计算 `condition_expr`
3. 命中第一条满足条件的边
4. 写入 `wf_ru_transition(auto_forward)`
5. 激活目标节点

### 并行网关

分叉：

- 为每个下游节点都生成一条新的 `wf_ru_instance_node`
- 如下游为审批节点，则分别生成 `wf_ru_task`

汇聚：

- 统计所有入边对应上游节点是否都已完成
- 全部完成后才继续往下推进

## 变量设计

### 实例级变量

存储在 `wf_ru_instance.variables`。

适合放：

- 表单核心字段
- 网关条件判断字段
- 动态审批人解析字段
- 多个后续节点都会读取的共享变量

判断标准：

- 只要多个节点、任务、网关都可能读取，就应放实例级变量
- 如果节点采用 `dynamic` 模式，待办查询所需的角色集合仍由宿主系统实时提供，不建议把“当前登录用户角色”固化到实例变量

### 节点级变量

存储在 `wf_ru_instance_node.node_variables`。

适合放：

- 当前节点本次处理的局部上下文
- 某次进入节点时的快照
- 仅用于该节点处理过程的中间结果

判断标准：

- 如果变量只服务于本节点本次运行，应放节点级变量

## 轨迹设计

### `wf_ru_transition`

作用：

- 记录运行中实例的每次流转
- 供运行中的实例详情查询
- 在实例结束前承担过程轨迹表职责

### `wf_hi_transition`

作用：

- 保存结束实例的完整流转历史
- 供审计、复盘、历史轨迹查询

两者关系：

- 实例运行中只写 `wf_ru_transition`
- 实例结束时统一迁移到 `wf_hi_transition`

## 待办查询与任务权限

### 待办查询

待办查询入参应至少包含：

- `user_id`
- `roles`

查询规则：

- `snapshot` 任务按 `assignee_id = user_id` 匹配
- `dynamic` 任务按 `candidate_roles` 与 `roles` 是否有交集匹配

### 任务处理权限

审批通过 / 驳回时，必须再次校验操作者权限：

- `snapshot`：操作者必须等于 `assignee_id`
- `dynamic`：操作者角色集合必须命中 `candidate_roles`

原因：

- 动态候选任务不能只在待办查询阶段做权限控制
- 即使用户知道 `task_id`，也不应绕过权限直接处理任务

## 结束归档规则

流程到达结束节点后，在同一事务内执行：

1. 更新 `wf_ru_instance.status` 为结束态
2. 写入 `ended_at`
3. 读取该实例的 `wf_ru_instance_node`、`wf_ru_task`、`wf_ru_transition`
4. 分别写入 `wf_hi_instance`、`wf_hi_instance_node`、`wf_hi_task`、`wf_hi_transition`
5. 写入 `archived_at`
6. 删除对应 `wf_ru_*` 数据

结果：

- 运行时表只保留未结束实例
- 历史表只保留已结束实例
- 从数据库层面能直接区分数据作用

## 这套方案的价值

- 接近 Flowable 一类主流引擎的 `RE / RU / HI` 分层思想
- 比直接照搬 Flowable 更适合审批流场景排查
- 保留显式 `transition` 表后，轨迹查询和问题定位更直观
- 在当前项目阶段实施成本可控，后续再扩展代价更低
