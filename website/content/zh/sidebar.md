---
title: 侧栏
description: 桌面应用导航栏、表面变体与图标折叠状态。
---

侧栏是应用的导航栏：标题、分组目的地、徽标与账户行。它报告选中了哪一项；当前页、子项以及是否折叠由页面持有。

## 应用导航

```go
bar := ui.Sidebar().Reset().Title("Viva Studio").Standard().Fixed()
bar.Group("工作区").
    Item(overviewID, "总览").Icon("O").Badge("12").Active(m.page == 0).
    Item(componentsID, "组件").Icon("C").Active(m.page == 1)
rail := bar.View("应用导航")
```

## 浮动变体

`Floating` 给导航栏自己的表面和描边条目，适合背景较忙的应用。

```go
bar.Floating()
```

## 图标折叠

`IconCollapse` 把导航栏变成图标条；折叠标记由页面保存，并据此切换按钮文案。

```go
bar.IconCollapse()
collapsed := m.collapsed
```
