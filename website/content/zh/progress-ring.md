---
title: 环形进度
description: 以环形展示的进度，支持状态色、不确定形态与分段。
---

环形进度把和进度条相同的确定值放进一个图标大小的空间：文件同步、部署步骤、配额。值仍是调用方的比例，环形同样会夹取越界值。

## 环形

`Circle()` 切换形状；`Size` 设定直径，值就是被填充的比例。

```go
ui.Progress(m.done / m.total).Circle().Size(80, 80)
```

## 状态

`Status` 按结果给环上色：完成用成功色，失败用危险色。

```go
ui.Progress(1).Circle().Status(ui.StatusSuccess)
ui.Progress(0.8).Circle().Status(ui.StatusDanger)
```

## 不确定与分段

`Indeterminate` 展示无法估计进度的工作；`Segments` 把环分成几步。两者何时切回确定值都由调用方决定。

```go
ui.Progress(0).Circle().Indeterminate()
ui.Progress(0.6).Segments(5)
```
