---
title: Tree Navigation
description: Keyboard navigation for a tree whose rows and expansion state the application owns.
---

A tree row model is flat: each row knows its depth and whether it is a branch. Navigation is a pure function over the visible rows, so the page can drive it from any key handler and keep the expansion state itself.

## Moving through the tree

`NavigateTree` takes the visible rows, the current row and the key, and returns the next row and the action it performed: expand, collapse or move.

```go
items := []ui.TreeNavigationItem{
    {Branch: true, Expanded: m.expanded},
    {Depth: 1}, {Depth: 1}, {Depth: 1},
}
visible := items[:1]
if m.expanded {
    visible = items[:]
}
next, action, handled := ui.NavigateTree(visible, m.selected, m.key, len(items))
if handled {
    switch action {
    case ui.TreeNavigationExpand:
        m.expanded = true
    case ui.TreeNavigationCollapse:
        m.expanded = false
    }
    m.selected = next
}
```

## Focus

The returned row is a model index; `demo.state.RowID(next)` gives the hit to focus. Keep focus visible: the tree reports the focused row with the keyboard ring, not a second selection.

```go
return gfx.EventResult{Focus: m.tree.RowID(next), FocusVisible: true, Handled: true, Repaint: true}
```
