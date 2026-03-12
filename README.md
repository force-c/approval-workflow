# approval-workflow

一个可嵌入其他 Go 工程的轻量工作流库。

## 当前能力

- 基于 `Node + Edge` 定义流程
- 支持流程定义发布
- 支持实例发起
- 支持审批任务通过/驳回
- 支持自动建表
- 支持宿主注入 `gorm.DB` 和日志实现

## 快速使用

```go
svc, err := workflow.New(
    workflow.WithDB(db),
    workflow.WithAutoMigrate(true),
    workflow.WithLogger(logger),
)
if err != nil {
    panic(err)
}
```
