---
title: Button Group
description: Related actions that share one border, horizontally or vertically.
---

A button group joins actions that belong together: alignment in an editor, a set of actions on a selection. Items keep their own variants and their own hit regions; the group only draws them as one control.

## Horizontal

The horizontal group is the default. One item is selected, and the caller keeps that index.

```go
group := m.buttonGroup
group.Reset().
    Item(ui.ID(), "Left").Outline().
    Item(ui.ID(), "Center").Outline().
    Item(ui.ID(), "Right").Outline().
    Selected(m.align).
    OnClick(m.selectAlignment)
group.View("Text alignment").FillWidth()
```

## Vertical

`Vertical` stacks the same items in a narrow column; every item keeps the same border and spacing.

```go
group.Reset().
    Vertical().
    Item(ui.ID(), "Left").Outline().
    Item(ui.ID(), "Center").Outline().
    Item(ui.ID(), "Right").Outline().
    Selected(m.align).
    OnClick(m.selectAlignment)
group.View("Text alignment").Width(160)
```

## Disabled

`Disabled` disables every item at once. The group keeps its shape and its labels, and no item can activate.

```go
group.Reset().
    Disabled().
    Item(ui.ID(), "Left").Outline().
    Item(ui.ID(), "Center").Outline().
    Item(ui.ID(), "Right").Outline()
group.View("Text alignment").FillWidth()
```

## Mixed variants

Each item keeps its own variant, so a destructive action can sit next to a neutral one without leaving the group.

```go
group.Reset().
    Item(ui.ID(), "Save").Outline().
    Item(ui.ID(), "Delete").DangerOutline().
    Item(ui.ID(), "Help").Link().
    OnClick(m.selectAction)
group.View("Actions").FillWidth()
```
