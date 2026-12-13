---
title: 步骤条
description: 按顺序展示任务阶段：已完成、进行中、未开始与出错。
---

步骤条说明流程走到哪里、还剩什么。已完成阶段打勾，当前阶段高亮，失败只标在停下的那一步，而不是把整条进度染红。

## 横向

默认的横向条适合结账或设置向导；`Clickable` 允许读者回到页面允许的更早阶段。

```go
steps.View("结账", &m.current, steps.Spec{Steps: m.stages, Clickable: true}).FillWidth()
```

## 紧凑

`Size: steps.Small` 把同一条步骤条塞进对话框或侧边栏行。

```go
steps.View("紧凑", &m.current, steps.Spec{Steps: m.stages, Size: steps.Small, Clickable: true}).FillWidth()
```

## 纵向与出错

`Direction: Vertical` 配 `Type: Dot` 适合窄列，`Status: Error` 给失败的那一步上色。

```go
steps.View("部署", &m.fail, steps.Spec{
    Steps: m.stages, Direction: steps.Vertical, Type: steps.Dot, Status: steps.Error,
})
```
