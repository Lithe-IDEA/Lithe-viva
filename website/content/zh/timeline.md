---
title: 时间线
description: 按发生顺序排列的事件，圆点用颜色说明结果。
---

时间线按从早到晚列出事件，每个事件有一个圆点，颜色承载结果。数据项由调用方持有；时间线负责排版并保持连接线对齐。

## 事件

每一项有时间、标题、可选描述和状态。圆点颜色就是状态，所以失败不需要再加一个标签。

```go
timeline.View("历史", timeline.Spec{
    Items:   m.events,
    Pending: "等待评审",
})
```

## 待办

`Pending` 在最后一个事件之后补一个空心点：还有事情没发生。当前步骤应该用它，而不是假装已经完成。

```go
timeline.View("历史", timeline.Spec{
    Items:   m.events,
    Pending: "进行中",
})
```

## 时间列

`LabelWidth` 把时间对齐成固定宽度的一列，长列表因此更容易扫读。

```go
timeline.View("历史", timeline.Spec{
    Items:      m.events,
    LabelWidth: 48,
})
```
