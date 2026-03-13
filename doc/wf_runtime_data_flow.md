# 审批流运行时与历史数据流转说明

## 目的

本文说明三件事：

- 哪些表存储定义模型
- 哪些表存储实时运行数据
- 流程结束后，运行时数据如何迁移到历史表
- 多租户场景下租户信息如何贯穿定义、运行和历史数据
- 缺少显式租户时默认租户如何兜底

## 表分类

### 定义模型表

| 表名 | 说明 |
| --- | --- |
| `wf_re_deployment` | 流程部署主表 |
| `wf_re_proc_def` | 流程定义表 |
| `wf_re_node` | 节点定义表 |
| `wf_re_edge` | 连线定义表 |

### 运行时表

| 表名 | 说明 |
| --- | --- |
| `wf_ru_instance` | 运行中的流程实例 |
| `wf_ru_instance_node` | 运行中的节点访问记录 |
| `wf_ru_task` | 运行中的任务记录 |
| `wf_ru_transition` | 运行中的轨迹记录 |

### 历史表

| 表名 | 说明 |
| --- | --- |
| `wf_hi_instance` | 已结束实例 |
| `wf_hi_instance_node` | 已结束实例节点历史 |
| `wf_hi_task` | 已结束实例任务历史 |
| `wf_hi_transition` | 已结束实例轨迹历史 |

## 总体原则

### `wf_re_*`

- 长期保留
- 只描述流程结构
- 不参与实例结束迁移
- 所有记录都带 `tenant_id`

### `wf_ru_*`

- 只保存运行中的实例数据
- 实例结束后不再保留
- 服务待办查询、当前状态查询、运行中轨迹查询
- 所有读写默认带当前租户过滤
- 如果业务服务配置了默认租户，则在上下文未传租户时自动回退到默认租户

### `wf_hi_*`

- 保存结束实例的完整归档
- 服务审计、已办查询、历史复盘
- 一旦写入后通常长期保留
- 归档后继续保留原始 `tenant_id`

## 生命周期说明

### 1. 发布流程定义版本

涉及表：

- `wf_re_deployment`
- `wf_re_proc_def`
- `wf_re_node`
- `wf_re_edge`

数据变化：

1. `wf_re_proc_def` 新增一条定义记录，并把当前版本的节点、连线和可选 `meta` 信息写入 `schema_json`
2. `wf_re_node` 写入该版本的全部节点
3. `wf_re_edge` 写入该版本的全部连线
4. `wf_re_deployment.current_proc_def_id` 指向最新激活定义

说明：

- 老实例继续绑定老版本
- 新实例发起时才会读取新版本
- 不同租户可以使用相同 `code`，版本号都从各自租户内的 `rev=1` 开始
- 业务服务如果未传 `tenant_id`，则优先尝试默认租户；两者都不存在时终止发布

### 2. 发起流程实例

涉及表：

- `wf_ru_instance`
- `wf_ru_instance_node`
- `wf_ru_transition`
- `wf_ru_task`

数据变化：

1. `wf_ru_instance` 新增一条 `running` 实例
2. `wf_ru_instance.proc_def_id` 固定绑定当前定义
3. `wf_ru_instance.variables` 写入实例级变量
4. `wf_ru_instance.current_node_codes` 写入当前活跃节点
5. `wf_ru_instance_node` 新增开始节点访问记录
6. `wf_ru_transition` 新增 `start` 或 `auto_forward`
7. 如果进入审批节点，则在 `wf_ru_task` 新增待办

补充规则：

- `snapshot` 模式下，`wf_ru_task.assignee_id` 写入实际审批人
- `dynamic` 模式下，`wf_ru_task.candidate_roles` 写入候选角色集合
- 发起实例时的租户解析顺序是：显式租户 -> 默认租户 -> 报错

### 3. 审批通过

涉及表：

- `wf_ru_task`
- `wf_ru_instance_node`
- `wf_ru_transition`
- `wf_ru_instance`

数据变化：

1. 当前 `wf_ru_task` 更新为 `approved`
2. 当前 `wf_ru_task.is_active` 置为 `false`
3. 当前 `wf_ru_instance_node` 更新为 `completed`
4. `wf_ru_transition` 新增 `approve`
5. 引擎继续查找下游节点
6. 如果下游是审批节点，新增新的 `wf_ru_task`
7. `wf_ru_instance.current_node_codes` 更新到下一个活跃节点

说明：

- 在实例未结束前，已完成任务仍保留在 `wf_ru_task`
- 不做单任务即时归档
- 动态候选任务在运行期不会因为角色变化改写任务记录，只在待办查询时按当前角色匹配

### 4. 网关自动流转

涉及表：

- `wf_ru_instance_node`
- `wf_ru_transition`
- `wf_ru_instance`
- 可能新增 `wf_ru_task`

数据变化：

1. 网关节点在 `wf_ru_instance_node` 中产生访问记录
2. 排他网关根据 `wf_ru_instance.variables` 计算出边
3. 并行网关可能激活多个下游节点
4. 每次自动推进都写入 `wf_ru_transition`
5. 如果命中审批节点，则生成 `wf_ru_task`

说明：

- 如果该审批节点是 `dynamic` 模式，则一个共享任务即可表达候选角色待办
- 如果该审批节点是 `snapshot` 模式，则会落具体审批人任务

### 5. 驳回

涉及表：

- `wf_ru_task`
- `wf_ru_instance_node`
- `wf_ru_transition`
- `wf_ru_instance`

数据变化：

1. 当前 `wf_ru_task` 更新为 `rejected`
2. 当前 `wf_ru_instance_node` 更新为 `rejected`
3. `wf_ru_transition` 新增 `reject`
4. 目标回退节点新增新的 `wf_ru_instance_node`
5. 目标回退节点生成新的 `wf_ru_task`
6. `wf_ru_instance.current_node_codes` 更新为回退后的节点

补充规则：

- 驳回后重新生成的任务继续沿用目标节点的 `assignment_mode`
- 因此回退节点可以仍然是快照审批，也可以是动态候选审批

### 6. 流程结束

涉及表：

- `wf_ru_instance`
- `wf_ru_instance_node`
- `wf_ru_task`
- `wf_ru_transition`
- `wf_hi_instance`
- `wf_hi_instance_node`
- `wf_hi_task`
- `wf_hi_transition`

数据变化：

1. 结束节点被写入 `wf_ru_instance_node`
2. 最后一条流转写入 `wf_ru_transition`
3. `wf_ru_instance.status` 更新为结束态，并写入 `ended_at`
4. 将该实例关联的全部 `wf_ru_*` 数据复制到对应 `wf_hi_*` 表
5. 在历史表写入 `archived_at`
6. 删除该实例在 `wf_ru_*` 表中的全部记录

结束后结果：

- `wf_ru_instance` 中不再有该实例
- `wf_ru_instance_node` / `wf_ru_task` / `wf_ru_transition` 中也不再有该实例
- 历史查询统一从 `wf_hi_*` 表读取

## 表职责总结

| 场景 | 主要表 |
| --- | --- |
| 发布流程版本 | `wf_re_deployment`、`wf_re_proc_def`、`wf_re_node`、`wf_re_edge` |
| 查看当前运行实例 | `wf_ru_instance` |
| 查看当前节点状态 | `wf_ru_instance_node` |
| 查看当前待办 | `wf_ru_task` |
| 查看运行中轨迹 | `wf_ru_transition` |
| 查看结束实例 | `wf_hi_instance` |
| 查看结束实例节点历史 | `wf_hi_instance_node` |
| 查看结束实例任务历史 | `wf_hi_task` |
| 查看结束实例完整轨迹 | `wf_hi_transition` |

待办查询补充说明：

- 查询运行中待办时，宿主系统应传入当前 `user_id` 和 `roles`
- `snapshot` 任务按 `assignee_id` 命中
- `dynamic` 任务按 `candidate_roles` 与当前角色集合交集命中

多租户查询补充说明：

- 业务 `Service` 只允许查询当前租户数据
- 平台 `AdminService` 支持：
  - `Current`：当前上下文租户
  - `Many`：指定一个或多个租户
  - `All`：全租户只读查询
- 平台管理查询当前覆盖：
  - 实例详情查询
  - 流程部署列表查询
  - 流程定义版本列表查询
  - 实例任务列表查询
  - 实例流转轨迹查询

## 设计收益

- 从表名就能直观看出数据职责
- 运行态和历史态天然分离
- 数据库排查问题时更清晰
- 与 Flowable 一类流程引擎的 `RE / RU / HI` 思路保持一致
