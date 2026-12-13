---
title: Progress
description: A determinate progress bar that clamps its boundaries.
---

Progress shows how far a known piece of work has come. The value is a caller-owned fraction between 0 and 1; the bar clamps anything outside that range, so a stray 1.4 never paints past the end.

## Determinate

One bar and one label: the label says what is running, the fraction says how much is left. Keep the number in the page so a retry can reset it.

```go
ui.Text("Uploading assets · 64%")
ui.Progress(0.64)
```

## States

Zero is queued, a fraction is running and one is complete. The same control expresses all three, so a list of jobs reads as one column of bars.

```go
labels := [...]string{"Queued", "Compiling", "Complete"}
values := [...]float32{0, 0.42, 1}
for index, label := range labels {
    ui.Column().Gap(8).Children(func() {
        ui.Text(label)
        ui.Progress(values[index])
    })
}
```

## Bounds

The bar clamps at both ends: a negative value paints empty and a value above one paints full. Treat that as a display rule, and fix the producer if the number is wrong.
