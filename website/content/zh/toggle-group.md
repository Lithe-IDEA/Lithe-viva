---
title: 切换组
description: 支持单选或多选的稳定按钮组。
---

切换组把同一种选择排成一行：对齐方式、文字样式、视图模式。组负责布局和键盘，选中结果归调用方所有——一个索引，或者一组状态位。

## 单选

`Single` 只保留一个选中索引；方向键移动选择，并在两端回绕。

```go
group := m.toggleGroup
group.Items("左对齐", "居中", "右对齐").
    Single(&m.alignment).Outline().SizeToFit()
group.View("文本对齐")
```

## 多选

`Multiple` 独立翻转每一项，调用方的切片记录哪些处于激活状态。

```go
group := m.toggleGroup
group.Items("粗体", "斜体", "下划线").
    Multiple(m.styles[:]).Outline().SizeToFit()
group.View("文本样式")
```

## 纵向与禁用

`Vertical` 让组竖排以适应窄栏，`Disable` 把某一项移出可达范围；方向键会自动跳过它。

```go
group := m.toggleGroup
group.Items("左对齐", "居中", "右对齐").
    Single(&m.alignment).Disable(2).Vertical().Outline()
group.View("文本对齐").Width(168)
```
