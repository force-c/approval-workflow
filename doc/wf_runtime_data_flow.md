# 审批流运行期数据与历史数据说明

## 目的

本文专门说明三件事：

- 哪些表存储实时运行数据
- 哪些表存储永久历史数据
- 从流程定义版本发布到流程结束，各表数据如何变化

本文中的 `definition` 可简写为 `def`。

## 表分类

### 一、定义数据

这类表保存流程结构，本身不属于“实例实时运行数据”，但会决定实例怎么跑。

| 表名 | 说明 | 生命周期 |
| --- | --- | --- |
| `wf_def` | 流程定义主表，保存 def 身份和当前生效版本指针 | 长期保留 |
| `wf_def_version` | 流程定义版本表，保存某个不可变版本 | 长期保留 |
| `wf_node` | 某个版本下的节点定义 | 长期保留 |
| `wf_edge` | 某个版本下的连线定义 | 长期保留 |

### 二、实时运行数据

这类表主要服务“当前正在跑的实例”和“当前待处理任务”。

| 表名 | 说明 | 是否实时主表 |
| --- | --- | --- |
| `wf_instance` | 流程实例主表，记录实例当前状态、当前活跃节点、实例变量 | 是 |
| `wf_instance_node` | 实例运行到某个节点的一次访问记录，包含当前节点状态和节点变量 | 是 |
| `wf_task` | 当前待办任务表，只保留活跃或刚处理完成但尚未归档的任务 | 是 |

说明：

- `wf_instance` 是实例当前视图
- `wf_instance_node` 是节点运行中的当前/阶段性明细
- `wf_task` 是待办工作台的核心来源

### 三、永久历史数据

这类表主要服务“轨迹审计”“已办查询”“历史回溯”，按设计应长期保留。

| 表名 | 说明 | 是否永久历史 |
| --- | --- | --- |
| `wf_transition` | 流程轨迹表，记录每次流转动作 | 是 |
| `wf_task_his` | 已办任务历史表，记录任务完成后的快照 | 是 |
| `wf_instance_his` | 可选实例归档表，结束实例量很大时再增加 | 可选 |

说明：

- `wf_transition` 更像审计日志
- `wf_task_his` 更像已办事实表
- `wf_instance_his` 不是第一版必需表

## 总体原则

### 实时表关注“当前怎么跑”

重点回答：

- 当前实例是否还在运行
- 当前卡在哪些节点
- 当前谁有待办
- 节点当前处理到什么状态

### 历史表关注“之前怎么跑过”

重点回答：

- 谁在什么时间做了什么动作
- 某个任务最终是谁处理的
- 处理时的实例变量、节点变量是什么
- 某个实例完整走过哪些路径

## 一次流程运行的数据变化

下面用“流程定义发布 -> 发起实例 -> 用户任务 -> 网关流转 -> 结束”说明数据变化。

### 1. 发布一个新的流程定义版本

假设管理员发布请假流程 `leave_apply` 的 V3。

涉及表：

- `wf_def`
- `wf_def_version`
- `wf_node`
- `wf_edge`

数据变化：

1. `wf_def_version` 新增一条版本记录，例如 `version_no = 3`
2. `wf_node` 写入 V3 下的全部节点
3. `wf_edge` 写入 V3 下的全部边
4. `wf_def.current_version` 和 `wf_def.current_version_id` 指向 V3

状态特点：

- 老实例仍绑定旧 `def_version_id`
- 新实例发起时才会使用 V3

### 2. 用户发起流程实例

假设用户发起一条请假申请。

涉及表：

- `wf_instance`
- `wf_instance_node`
- `wf_transition`
- `wf_task`（如果开始后直接进入审批节点）

数据变化：

1. `wf_instance` 新增一条实例记录，状态为 `running`
2. `wf_instance.def_version_id` 固定绑定发布时选中的版本
3. `wf_instance.variables` 写入实例级变量，例如请假天数、申请人部门
4. `wf_instance.current_node_codes` 写入当前活跃节点
5. `wf_instance_node` 新增开始节点访问记录
6. 引擎自动从开始节点推进到下一个节点
7. `wf_transition` 新增一条 `start` 或 `auto_forward` 流转记录
8. 如果下一个节点是 `user_task`，`wf_task` 新增待办记录，状态为 `pending`

此时各表分工：

- `wf_instance` 告诉你这个流程正在运行
- `wf_instance_node` 告诉你当前进入了哪个节点
- `wf_task` 告诉你谁需要处理
- `wf_transition` 留下发起和自动推进的轨迹

### 3. 进入用户任务节点

假设流程进入 `manager_audit` 节点。

涉及表：

- `wf_instance_node`
- `wf_task`

数据变化：

1. `wf_instance_node` 新增一条 `manager_audit` 记录，状态为 `active`
2. 如果该节点需要局部上下文，写入 `node_variables`
3. `wf_task` 新增一条待办，`task_status = pending`
4. `wf_instance.current_node_codes` 更新为 `["manager_audit"]`

此时：

- 工作台查询待办主要查 `wf_task`
- 查看流程当前停在哪，主要查 `wf_instance`

### 4. 用户审批通过

假设主管审批通过。

涉及表：

- `wf_task`
- `wf_task_his`
- `wf_instance_node`
- `wf_transition`
- `wf_instance`

数据变化：

1. `wf_task.task_status` 从 `pending` 更新为 `approved`
2. `wf_task.is_active` 置为 `false`
3. `wf_task_his` 插入一条历史任务快照
4. `wf_instance_node` 对应节点状态更新为 `completed`
5. `wf_instance_node.finished_at` 写入完成时间
6. `wf_transition` 新增一条 `approve` 记录
7. 引擎继续寻找下游节点，并更新 `wf_instance.current_node_codes`

数据迁移关系：

- `wf_task` 中的待办完成后，核心审计信息转入 `wf_task_his`
- `wf_transition` 永久保留这次“谁审批通过了”的轨迹

### 5. 网关流转

网关一般不会产生用户待办，但会改变节点运行状态和流转轨迹。

#### 5.1 排他网关

假设主管审批后进入“请假天数判断网关”。

涉及表：

- `wf_instance_node`
- `wf_transition`
- `wf_instance`
- 可能新增 `wf_task`

数据变化：

1. `wf_instance_node` 新增一条排他网关访问记录
2. 网关根据 `wf_instance.variables` 判断条件
3. 命中一条出边后，`wf_transition` 新增一条 `auto_forward`
4. 网关节点自身可立即标记为 `completed`
5. `wf_instance.current_node_codes` 改为命中的下游节点
6. 如果下游是审批节点，新增对应 `wf_task`

关键点：

- 排他网关通常读取实例级变量
- 网关本身更多留下轨迹，不沉淀任务历史

#### 5.2 并行网关

假设流程分叉到财务审批和安全审批两个分支。

涉及表：

- `wf_instance_node`
- `wf_task`
- `wf_transition`
- `wf_instance`

数据变化：

1. `split` 网关新增访问记录
2. 为每个下游节点新增一条 `wf_instance_node`
3. 为每个审批分支新增一条 `wf_task`
4. `wf_instance.current_node_codes` 同时写入多个活跃节点
5. 后续各分支审批完成时，各自写入 `wf_task_his` 和 `wf_transition`
6. 到 `join` 网关时，只有全部要求分支完成后才继续推进

关键点：

- 并行态下，`wf_instance` 反映多个当前节点
- `wf_instance_node` 记录每个分支各自的状态
- `wf_task` 会同时存在多条活跃待办

### 6. 驳回或自由驳回

如果当前任务被驳回，不会结束所有历史，而是产生新一轮运行记录。

涉及表：

- `wf_task`
- `wf_task_his`
- `wf_instance_node`
- `wf_transition`
- `wf_instance`
- 可能新增新的 `wf_task`

数据变化：

1. 当前 `wf_task` 更新为 `rejected`
2. 插入 `wf_task_his`
3. 当前 `wf_instance_node` 标记为 `rejected`
4. `wf_transition` 新增 `reject` 或 `free_reject`
5. 目标退回节点新增新一条 `wf_instance_node`
6. 为新节点生成新的 `wf_task`
7. `wf_instance.current_node_codes` 更新为退回后的节点

关键点：

- 不要复用旧的节点运行记录
- 同一个 `node_code` 在 `wf_instance_node` 中可以出现多次
- 这样才能清楚区分“第一次到达”和“驳回后再次到达”

### 7. 流程结束

结束可能来自“正常完成”或“驳回终止/撤销”。

涉及表：

- `wf_instance`
- `wf_instance_node`
- `wf_transition`
- 可选 `wf_instance_his`

正常完成时的数据变化：

1. 结束节点新增一条 `wf_instance_node`
2. 最后一条 `wf_transition` 指向 `end`
3. `wf_instance.status` 更新为 `completed`
4. `wf_instance.current_node_codes` 置空数组
5. `wf_instance.ended_at` 写入结束时间

如果未来要做物理归档：

1. 可把已结束的 `wf_instance` 搬迁到 `wf_instance_his`
2. `wf_transition` 与 `wf_task_his` 仍保留为长期历史数据

## 一个完整视角下的表状态迁移

| 阶段 | 实时主表变化 | 历史表变化 |
| --- | --- | --- |
| 发布流程版本 | 无实例数据变化 | 无 |
| 发起实例 | `wf_instance`、`wf_instance_node` 新增 | `wf_transition` 记发起轨迹 |
| 进入审批节点 | `wf_task` 新增待办 | 无 |
| 审批通过 | `wf_task` 完成，`wf_instance_node` 完成，`wf_instance` 推进 | `wf_task_his` 新增，`wf_transition` 新增 |
| 网关自动流转 | `wf_instance_node`、`wf_instance` 更新，可能新增 `wf_task` | `wf_transition` 新增 |
| 驳回/自由驳回 | 当前节点与任务结束，目标节点和新任务重新生成 | `wf_task_his`、`wf_transition` 新增 |
| 流程结束 | `wf_instance` 状态变为结束态 | 历史表继续长期保留 |

## 建议的查询口径

### 看当前运行情况

优先查询：

- `wf_instance`
- `wf_instance_node`
- `wf_task`

### 看历史审批和轨迹

优先查询：

- `wf_task_his`
- `wf_transition`

### 看定义结构

优先查询：

- `wf_def`
- `wf_def_version`
- `wf_node`
- `wf_edge`

## 推荐落地原则

- `wf_task` 只承担待办和当前任务查询，不要和已办混查
- `wf_task_his` 作为稳定历史口径，面向审计和已办
- `wf_transition` 作为统一轨迹口径，面向流转追踪
- `wf_instance` 保持“当前实例状态单一事实来源”
- 如果未来历史实例很多，再考虑把结束实例从 `wf_instance` 归档到 `wf_instance_his`
