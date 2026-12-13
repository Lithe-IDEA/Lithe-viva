---
title: Split Button
description: A primary action joined to a menu trigger, with separate focus and names.
---

A split button is the right control when one action is the obvious default and a few related actions are occasional. The left target performs the primary action; the right target opens the menu. They share one surface but keep separate keyboard focus, hit regions and accessible names.

## Two targets

Declare both ids and the labels. `Chosen` reports which target was activated, and the caller decides what each one means.

```go
d := ui.SplitButton(ui.SplitButtonSpec{
    PrimaryID: m.saveID, MenuID: m.moreID,
    Label: "Save", MenuLabel: "More save actions",
    Open: m.menuOpen,
})
if id, ok := d.Chosen(); ok {
    switch id {
    case m.saveID:
        m.saved++
    case m.moreID:
        m.menuOpen = !m.menuOpen
    }
}
```

## Open state

`Open` is the caller's state, so the menu can stay open across frames and close when the action runs. Show what happened next to the control, not inside it.

```go
status := "Primary: Save · Menu: closed"
if m.saved > 0 {
    status = "Primary triggered"
}
if m.menuOpen {
    status += " · Menu: open"
}
ui.Text(status).Muted()
```
