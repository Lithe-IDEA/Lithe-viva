---
title: Drawer
description: A modal surface that enters from a viewport edge with explicit close semantics.
---

A drawer brings a panel in from an edge: bottom for a short edit, right for details. It is modal like a dialog — focus stays inside, the scrim blocks the page — but the panel keeps the edge's shape instead of centering.

## Bottom drawer

```go
ui.Drawer(&m.open, "Workspace settings", ui.DrawerSpec{
    Side: ui.DrawerBottom, Size: 248,
    Description: "Applies immediately.", Swipe: true,
}, m.body, m.footer)
```

## Side drawer

The same API with `DrawerRight` and a width; the modal contract does not change with the side.

```go
spec.Side, spec.Size = ui.DrawerRight, 300
```

## Disabled

`Disabled` keeps the structure visible and turns interaction off, which is what a read-only preview of the panel needs.

```go
spec.Disabled = true
```
