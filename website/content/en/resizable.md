---
title: Resizable
description: A splitter that returns the exact panel geometry for horizontal and vertical layouts.
---

A resizable splitter divides a stage into two panes the reader can resize. Dragging the handle moves the boundary; the control reports the position, and the page lays out its own content with the geometry it gets back.

## Horizontal

One row with two panes and a splitter between them; `Mins` keeps either side from collapsing.

```go
box := ui.Splitter(&m.split).Mins(120, 200).Hit(handle, "Resize editor panels")
ui.Row().Height(200).Children(func() {
    ui.Column().Width(m.split.Pos).Background(theme.Muted)
    box
    ui.Column().Grow(1).Basis(0).Background(theme.CardElevated)
})
```

## Vertical

The same splitter in a column, for a navigator above a preview.

```go
ui.Column().Height(200).Children(func() {
    ui.Row().Height(m.split.Pos).Background(theme.Muted)
    box
    ui.Row().Grow(1).Basis(0).Background(theme.CardElevated)
})
```

## Disabled

`Disabled(true)` keeps the handle and the panes but takes away the interaction, which is what a locked layout needs.

```go
box = box.Disabled(true)
```
