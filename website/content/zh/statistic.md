---
title: 统计数值
description: 标题加一个大号数字，支持小数位、千分位、前后缀与状态色。
---

统计数值把一个数字放到读者面前：标题、数值、以及该怎么读它。它用于仪表盘和摘要，不用于可编辑的数量。

## 数值

`Precision` 固定小数位，`Group` 加千分位，`Suffix` 带单位。数字与页面其他地方用的是同一份数据。

```go
m.sessions = statistic.New()
m.sessions.View(statistic.Spec{Title: "活跃会话", Value: m.count, Group: true})
m.latency.View(statistic.Spec{Title: "延迟", Value: m.ms, Precision: 1, Suffix: " ms"})
```

## 状态色

`Status` 按含义给数值着色：延迟在预算内是成功色，错误率是危险色。

```go
demo.latency.View(statistic.Spec{Title: "延迟", Value: 23.46, Precision: 1, Suffix: " ms", Status: ui.StatusSuccess})
demo.errors.View(statistic.Spec{Title: "错误率", Value: 4.2, Precision: 1, Suffix: "%", Status: ui.StatusDanger})
```

## 无数据

NaN 或无穷不是可以打印的数字：统计数值显示破折号，布局保持不变，读者看到的是「缺数据」而不是 `NaN`。

```go
demo.missing.View(statistic.Spec{Title: "无数据", Value: math.NaN()})
```
