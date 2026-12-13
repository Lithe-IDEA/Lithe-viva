---
title: Tooltip
description: A synchronous overlay whose open policy and delay the caller owns.
---

A tooltip explains a control on hover or focus. It opens synchronously — no background timer — and the page decides when: on hover, on click, or only when the control's name is not enough.

## Hover

Attach the text to the control and pick the side. The tip is the control's description, not a second label.

```go
ui.Button("Hover or click").Self(ui.Start).
    Tooltip("Native synchronous tooltip, no background timer").
    TooltipOn(ui.TooltipTop)
```

## Four sides

Every side is available: `TooltipTop`, `TooltipRight`, `TooltipBottom` and `TooltipLeft`. Place controls far enough apart that a tip does not cover its neighbour.

```go
ui.Button("Right").Tooltip("Right").TooltipOn(ui.TooltipRight)
```

## Clamped

Near the viewport edge the tip is clamped inside the window, so an edge-aligned trigger still shows the whole text.

```go
ui.Button("Near the edge").Self(ui.End).
    Tooltip("Clamped to the viewport").TooltipOn(ui.TooltipBottom)
```
