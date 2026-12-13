---
title: Dialog
description: A modal window with real open, confirm, cancel and close semantics.
---

A dialog takes over the window for one task and returns a decision. It traps focus, closes on confirm, cancel, its close button or Escape, and reports which path ended it; the page keeps the open bool and the result.

## Opening

```go
if ui.Button("Open dialog").Hit(dialogOpen, "Open dialog").Clicked() {
    m.open = true
}
ui.Text(m.result).Muted()
```

## Confirm and cancel

The footer declares both answers; each closes the dialog with its own result string, so the page can show what happened.

```go
if ui.Button("Cancel").Hit(dialogCancel, "Cancel").Outline().Clicked() {
    m.close("Canceled")
}
if ui.Button("Confirm").Hit(dialogConfirm, "Confirm").Clicked() {
    m.close("Confirmed")
}
```

## Destructive actions

A destructive confirm uses the danger variant and says what cannot be undone in the description; the dialog never decides that for the page.

```go
confirm := ui.Button("Confirm").Hit(dialogConfirm, "Confirm")
if m.destructive {
    confirm.Danger()
}
```
