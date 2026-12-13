---
title: 时间选择
description: 滚动时、分列的时间选择，可加秒。
---

时间选择打开时、分两列；点击数字选中，方向键在当前列移动，左右键换列。时间由页面持有，选中即生效。

## 选择时间

```go
m.start = timepicker.New().Placeholder("Pick a time").MinuteStep(5)
m.start.View("开始时间", &m.time).Width(200)
```

## 带秒

`Seconds()` 增加第三列；`SecondStep` 限定可选的秒。

```go
m.exact = timepicker.New().Seconds().MinuteStep(5)
```

## 步长

分与秒的步长让列表保持简短：五分钟步长适合排期，一分钟步长适合日志筛选。
