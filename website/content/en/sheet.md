---
title: Sheet
description: A modal panel that enters from a desktop edge with focus trapping.
---

A sheet slides in from an edge and covers part of the view: settings, details, a short edit flow. It traps focus, closes on its own controls, and keeps the work underneath visible enough that the reader knows where they will return.

## Right panel

```go
ui.Drawer(&m.open, "Project settings", ui.DrawerSpec{
    Side: ui.DrawerRight, Size: 360,
    Description: "Changes remain caller-owned until Save.",
}, m.body, m.footer)
```

## Bottom panel

The same API with `DrawerBottom` and a shorter size, for a strip that asks one question.

```go
spec.Side, spec.Size = ui.DrawerBottom, 230
```

## When to use it

A sheet is for work beside the current view. A decision that must block everything is an alert dialog; a short confirmation anchored to a control is a popconfirm.
