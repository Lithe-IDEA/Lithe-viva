---
title: Toggle
description: Compact two-state actions whose active bits the caller keeps.
---

A toggle stays pressed or unpressed, and the caller owns that bit. Use it for formatting and view options that apply immediately, not for choices that need a confirm step.

## Format bits

Each toggle keeps its own bit, so pressing B does not clear I.

```go
ui.Row().Gap(12).Children(func() {
    ui.Toggle(&m.bold, "B").Outline()
    ui.Toggle(&m.italic, "I").Outline()
    ui.Toggle(&m.underline, "U").Outline()
})
ui.Text("Each button keeps its own active bit.").Muted()
```

## Sizes

Sizes are chained options; leaving them out keeps `Medium`, which lines the toggle up with fields and buttons.

```go
ui.Row().Gap(16).Items(ui.Center).Children(func() {
    ui.Toggle(&m.small, "Small").Small()
    ui.Toggle(&m.large, "Large").Large().Outline()
})
```

## Validation and disabled

`Invalid` marks a toggle whose value needs attention; `Disabled` keeps the value visible but stops changes. Neither hides the label.

```go
m.invalid = true
ui.Row().Gap(16).Children(func() {
    ui.Toggle(&m.invalid, "Invalid").Outline().Invalid(true)
    ui.Toggle(&m.disabled, "Disabled").Outline().Disabled(true)
})
```
