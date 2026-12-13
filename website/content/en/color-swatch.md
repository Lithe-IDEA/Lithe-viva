---
title: Color Swatch
description: A row of colour choices with a selected ring and a disabled option.
---

A colour swatch row picks one colour from a small palette. The selected swatch shows a ring, the page keeps the value, and a swatch can be disabled without hiding it.

## Palette

Each swatch is a hit; `TabStop` makes the current choice reachable from the keyboard, and clicking another one reports the new colour.

```go
colors := [...]ui.Color{{}, ui.RGB(33, 196, 94), ui.RGB(59, 130, 245), ui.RGB(240, 69, 69)}
for index, color := range colors {
    swatch := ui.ColorSwatch(color, m.color == color, labels[index]).TabStop(m.color == color)
    if index == 3 {
        swatch = swatch.Disabled(true)
    }
    if swatch.Clicked() {
        m.color = color
    }
}
```

## No colour

An empty colour is a valid value: the first swatch shows a ring but no fill, so the reader can go back to "use the default".
