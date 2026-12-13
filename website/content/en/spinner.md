---
title: Spinner
description: A light loading indicator whose phase the caller advances.
---

A spinner says work is running without claiming how long it will take. The component draws one frame; advancing the phase and scheduling the next paint stay with the caller, so an idle window never animates on its own.

## Loading row

One spinner beside the text that says what is happening. The phase is a frame number from 0 to 7.

```go
components.PaintSpinner(canvas, theme, bounds, components.SpinnerPhase(2))
ui.Text("Syncing workspace…")
```

## Phases

All eight frames side by side: each one is a discrete state, not an animation. The caller decides the step, so reduced motion can freeze the phase.

```go
for index := range 8 {
    components.PaintSpinner(canvas, theme, bounds[index], components.SpinnerPhase(index))
}
```

## Sizes

The glyph is at most 16px and stays centred in larger bounds, so the same spinner fits a 16px inline slot and a 48px dialog.

```go
ui.Column().Size(48, 48).Center().Border(1, theme.Border).Radius(5).Children(func() {
    ui.Spinner()
})
```
