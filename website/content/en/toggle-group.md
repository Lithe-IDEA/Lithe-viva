---
title: Toggle Group
description: Stable groups with single or multiple selection.
---

A toggle group repeats one choice across a row: alignment, text style, view mode. The group owns the layout and the keyboard; the selection belongs to the caller, as one index or as an array of bits.

## Single selection

`Single` keeps exactly one selected index. Arrow keys move the selection and wrap at the ends.

```go
group := m.toggleGroup
group.Items("Left", "Center", "Right").
    Single(&m.alignment).Outline().SizeToFit()
group.View("Text alignment")
```

## Multiple selection

`Multiple` flips each option independently; the caller's slice says which are active.

```go
group := m.toggleGroup
group.Items("Bold", "Italic", "Underline").
    Multiple(m.styles[:]).Outline().SizeToFit()
group.View("Text styles")
```

## Vertical and disabled

`Vertical` stacks the group for a narrow column, and `Disable` takes one index out of reach; arrow keys skip it.

```go
group := m.toggleGroup
group.Items("Left", "Center", "Right").
    Single(&m.alignment).Disable(2).Vertical().Outline()
group.View("Text alignment").Width(168)
```
