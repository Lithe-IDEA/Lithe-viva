---
title: 分隔器
description: 返回精确面板几何的横向与纵向分隔器。
---

分隔器把舞台分成两栏，读者可以调整大小。拖动抓手移动边界；控件报告位置，页面用返回的几何排布自己的内容。

## 横向

一行两栏，中间是分隔器；`Mins` 防止任意一侧被压没。

```go
box := ui.Splitter(&m.split).Mins(120, 200).Hit(handle, "调整编辑器面板")
ui.Row().Height(200).Children(func() {
    ui.Column().Width(m.split.Pos).Background(theme.Muted)
    box
    ui.Column().Grow(1).Basis(0).Background(theme.CardElevated)
})
```

## 纵向

同一个分隔器放进列，用于导航在上、预览在下。

```go
ui.Column().Height(200).Children(func() {
    ui.Row().Height(m.split.Pos).Background(theme.Muted)
    box
    ui.Row().Grow(1).Basis(0).Background(theme.CardElevated)
})
```

## 禁用

`Disabled(true)` 保留抓手与面板，只去掉交互，锁定布局时用它。

```go
box = box.Disabled(true)
```
