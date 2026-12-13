---
title: Steps
description: "Task stages in order: done, current, pending and failed."
---

Steps show where a flow is and what is left. Completed stages are checked, the current one is highlighted, and a failure marks the stage that stopped instead of colouring the whole bar.

## Horizontal

The default bar works for a checkout or a setup wizard; `Clickable` lets the reader jump back to an earlier stage the page allows.

```go
steps.View("Checkout", &m.current, steps.Spec{Steps: m.stages, Clickable: true}).FillWidth()
```

## Compact

`Size: steps.Small` fits the same bar into a dialog or a sidebar row.

```go
steps.View("Compact", &m.current, steps.Spec{Steps: m.stages, Size: steps.Small, Clickable: true}).FillWidth()
```

## Vertical and error

`Direction: Vertical` with `Type: Dot` suits a narrow column, and `Status: Error` colours the stage that failed.

```go
steps.View("Deploy", &m.fail, steps.Spec{
    Steps: m.stages, Direction: steps.Vertical, Type: steps.Dot, Status: steps.Error,
})
```
