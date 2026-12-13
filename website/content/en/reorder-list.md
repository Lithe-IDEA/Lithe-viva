---
title: Reorder List
description: A list the reader reorders by dragging a handle, or with the keyboard.
---

Reorder list turns a normal list into an ordered one. Dragging the handle moves an item; the arrow keys move it from the keyboard, and Escape cancels a drag that has not been dropped. The order is the page's slice, and the control reports the move.

## Handles

`Handle` declares the hit that starts a drag, so the row can still be clicked for its own action.

```go
m.list.Key = func(i int) int { return i }
m.list.Reorder = m.move
m.list.Handle = m.handles
ui.List(&m.list, len(m.items), func(row ui.ListRow) {
    row.Element.Height(48).PadX(12).Gap(12).Items(ui.Center).Children(func() {
        ui.Icon(m.gripIcon).Size(16, 16).
            Hit(m.handles.At(row.Index), "Reorder "+m.items[row.Index])
        ui.Text(m.items[row.Index]).Grow(1)
    })
}).Label("Shortcuts")
```

## Keyboard

While an item is focused, the arrows move it and Escape restores the order it had when the drag started.
