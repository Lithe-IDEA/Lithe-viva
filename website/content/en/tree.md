---
title: Tree
description: A compact tree whose flat rows, expansion and selection the application owns.
---

A tree shows a hierarchy the caller has already flattened: each row is a row number, with its depth and whether it is a group. The tree draws disclosure, selection and the disabled state; expansion and the selected row stay page state.

## Expandable rows

A group row toggles its branch. The caller flips one flag and decides how many rows the model now has; the tree only reports the toggle.

```go
demo.state.Node = demo.node
ui.Tree(&demo.state, rows, demo.label, demo.content).Height(float32(rows) * demo.height)
if i, ok := demo.state.Toggled(); ok && i == 0 {
    m.expanded = !m.expanded
}
```

## Selection

`Chosen` reports the row the reader activated; the page stores it. Selection is painting, not hidden state: the caller marks the selected row in `node`.

```go
node.Selected = demo.choose && demo.selected == int32(i-1)
if i, ok := demo.state.Chosen(); ok && i > 0 {
    m.selected = int32(i - 1)
}
```

## Disabled

A disabled tree keeps its rows, depth and labels but no group opens and no row is chosen. Nothing about the content needs to change for it.

```go
demo.disabled = true
```
