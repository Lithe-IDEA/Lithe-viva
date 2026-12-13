---
title: 按钮组
description: 共享一条边框的一组相关操作，可水平或垂直排列。
---

按钮组把属于同一件事的操作并在一起：编辑器里的对齐方式、选中项上的一组动作。每一项保留自己的变体和命中区域，组只负责把它们画成一个控件。

## 水平排列

默认是水平组。组内只有一个选中项，选中索引由调用方保存。

```go
group := m.buttonGroup
group.Reset().
    Item(ui.ID(), "左对齐").Outline().
    Item(ui.ID(), "居中").Outline().
    Item(ui.ID(), "右对齐").Outline().
    Selected(m.align).
    OnClick(m.selectAlignment)
group.View("文本对齐").FillWidth()
```

## 垂直排列

`Vertical` 把同样的项竖排在窄栏里，边框和间距保持一致。

```go
group.Reset().
    Vertical().
    Item(ui.ID(), "左对齐").Outline().
    Item(ui.ID(), "居中").Outline().
    Item(ui.ID(), "右对齐").Outline().
    Selected(m.align).
    OnClick(m.selectAlignment)
group.View("文本对齐").Width(160)
```

## 禁用

`Disabled` 一次性禁用整组：形状和文字都保留，但任何一项都不能激活。

```go
group.Reset().
    Disabled().
    Item(ui.ID(), "左对齐").Outline().
    Item(ui.ID(), "居中").Outline().
    Item(ui.ID(), "右对齐").Outline()
group.View("文本对齐").FillWidth()
```

## 混合变体

每一项保留自己的变体，危险操作可以和中立操作并排，而不必拆出组。

```go
group.Reset().
    Item(ui.ID(), "保存").Outline().
    Item(ui.ID(), "删除").DangerOutline().
    Item(ui.ID(), "帮助").Link().
    OnClick(m.selectAction)
group.View("操作").FillWidth()
```
