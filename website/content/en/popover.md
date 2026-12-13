---
title: Popover
description: An anchored, dismissible panel that starts no background work.
---

A popover opens beside the control that triggered it and closes when the reader is done. It is not a dialog: focus is not trapped, the page stays usable, and the popover never starts a timer or a worker to decide when it should close.

## Anchored panel

```go
trigger := ui.Button("Open details").Outline().Hit(triggerID, "Open details")
ui.Popover(trigger, &m.open, ui.PopoverSpec{
    Title: "Native surface",
    Description: "Clamped to the current viewport without timers.",
    Scope: scope, DismissID: dismiss,
}, m.body)
```

## Custom content

The page supplies the body, so a popover can hold a toggle or a short form; `DismissID` keeps Escape and the scrim behaving the same in both cases.

```go
if ui.Button(status).Secondary().Hit(actionID, status).Clicked() {
    m.enabled = !m.enabled
}
```

## Choosing the overlay

Popover for a panel that stays open while the reader works in it; tooltip for a label; dialog when the page must not be used behind it.
