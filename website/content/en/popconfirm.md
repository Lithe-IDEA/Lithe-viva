---
title: Popconfirm
description: A lightweight inline confirmation anchored to its trigger.
---

A popconfirm asks before a small, reversible action without opening a full dialog. It anchors to the trigger, closes on confirm or cancel, and reports which one happened so the page can run the action.

## Confirming

```go
trigger := ui.Button("Remove host").Outline()
if trigger.Clicked() {
    m.pc.Open()
}
m.pc.View(trigger, popconfirm.Spec{
    Title: "Remove build-01?",
    Description: "The host and its saved settings are deleted.",
    OkLabel: "Remove", CancelLabel: "Cancel", Danger: true,
})
if m.pc.Confirmed() {
    m.remove()
}
```

## When to use it

Use it for one follow-up question on a control the reader already pressed. Anything that needs several fields or a scroll is a dialog, not a popconfirm.
