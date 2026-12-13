---
title: 提示
description: 同步浮层，开启时机与延时由调用方决定。
---

提示在悬停或聚焦时解释控件。它同步打开、没有后台计时器，何时打开由页面决定：悬停时、点击时，或只在控件名称不够用时。

## 悬停

把文字挂到控件上并选择方向。提示是控件的说明，不是第二个标签。

```go
ui.Button("悬停或点击").Self(ui.Start).
    Tooltip("原生同步提示，无后台延时器").
    TooltipOn(ui.TooltipTop)
```

## 四个方向

四个方向都可用：`TooltipTop`、`TooltipRight`、`TooltipBottom`、`TooltipLeft`。控件之间要留出空间，提示才不会盖住邻居。

```go
ui.Button("右").Tooltip("右").TooltipOn(ui.TooltipRight)
```

## 视口约束

靠近视口边缘时提示会被夹在窗口内，边缘对齐的触发器也能完整显示文字。

```go
ui.Button("靠近边缘").Self(ui.End).
    Tooltip("限制在视口内").TooltipOn(ui.TooltipBottom)
```
