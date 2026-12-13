---
title: 滚动区域
description: 裁剪内容并提供原生滚动条几何，偏移由调用方持有。
---

滚动区域裁剪比视口更大的内容，并给读者原生滚动条。偏移归页面所有，因此同一个值同时驱动滚动条、内容位置以及其他依赖读者位置的东西。

## 纵向

```go
scroll := ui.Scroll().Height(220).Scrollbars().
    Hit(viewport, "可滚动活动").
    ScrollbarIDs(verticalBar, horizontalBar)
```

## 双轴

`Sideways()` 增加水平滚动条；内容宽度可以超过视口，两个方向的偏移都会更新。

```go
scroll = scroll.Sideways()
```

## 偏移

绘制后从滚动状态读取偏移；页面恢复位置时再写回。控件从不保存私有滚动偏移。
