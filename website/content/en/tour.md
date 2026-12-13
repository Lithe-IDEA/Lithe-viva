---
title: Tour
description: A guided walkthrough that points at page targets step by step.
---

A tour explains a flow in place: each step points at a control the page already draws and keeps the rest of the interface intact. The page owns the step list and calls the tour when it wants; finishing is reported once.

## Starting and finishing

```go
m.tour = tour.New()
m.tour.Target(0, save)
m.tour.View(tour.Spec{Steps: m.steps})
if m.tour.Finished() {
    m.tourSeen = true
}
```

## Targets

`Target` attaches a step to a control the page declares: the tour borrows the geometry, it does not move or restyle the control. Steps whose target is not on screen should be skipped by the page rather than shown pointing at nothing.
