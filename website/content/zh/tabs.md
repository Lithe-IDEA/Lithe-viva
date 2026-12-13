---
title: 标签页
description: 选中索引由调用方持有的标签页导航。
---

标签页切换同一区域的内容。选中索引是页面的值；控件绘制标签条、处理方向键并报告选中的标签，下方渲染什么由页面决定。

## 分段标签

```go
ui.Tabs(&m.tab, labels, m.tabLabel)
m.panel(theme, int(m.tab))
```

## 图标

`TabIcons` 给每个标签加图标，不改变命中顺序；图标与文字作为一个整体居中。

```go
ui.Tabs(&m.tab, labels, m.tabLabel).TabIcons(icon)
```

## 线形

`Line` 去掉表面，只在活动标签下显示两像素指示条。

```go
strip := ui.Tabs(&m.tab, labels, m.tabLabel)
strip.Line()
```

## 纵向

`Vertical` 把标签竖向排列，内容放在旁边。

```go
ui.Tabs(&m.tab, labels, m.tabLabel).Line().Vertical()
```
