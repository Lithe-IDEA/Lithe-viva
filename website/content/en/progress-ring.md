---
title: Progress Ring
description: The progress bar as a ring, with status colours, an indeterminate form and segments.
---

A progress ring shows the same determinate value as the bar but in the space of an icon: file sync, a deployment step, a quota. The value is the caller's fraction; the ring clamps it like the bar does.

## Ring

`Circle()` switches the shape; `Size` sets the diameter and the value is the fraction that is filled.

```go
ui.Progress(m.done / m.total).Circle().Size(80, 80)
```

## Status

`Status` colours the ring by outcome: success when complete, danger when the step failed.

```go
ui.Progress(1).Circle().Status(ui.StatusSuccess)
ui.Progress(0.8).Circle().Status(ui.StatusDanger)
```

## Indeterminate and segments

`Indeterminate` shows work whose extent is unknown; `Segments` divides the ring into steps. Both keep the caller in charge of when to switch back to a value.

```go
ui.Progress(0).Circle().Indeterminate()
ui.Progress(0.6).Segments(5)
```
