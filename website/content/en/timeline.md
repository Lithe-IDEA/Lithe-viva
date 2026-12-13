---
title: Timeline
description: Events in the order they happened, with a dot that says how each went.
---

A timeline lists events oldest first and marks each with a dot whose colour carries the outcome. The caller owns the items; the timeline lays them out and keeps the connecting rule straight.

## Events

Each item has a time, a title, an optional description and a status. The dot colour is the status, so a failure stands out without a second label.

```go
timeline.View("History", timeline.Spec{
    Items:   m.events,
    Pending: "Waiting for review",
})
```

## Pending

`Pending` adds a hollow dot after the last event: something is still to come. Use it for the current step rather than pretending it already happened.

```go
timeline.View("History", timeline.Spec{
    Items:   m.events,
    Pending: "In progress",
})
```

## Label column

`LabelWidth` aligns the times into a column of that width, which keeps long lists scannable.

```go
timeline.View("History", timeline.Spec{
    Items:      m.events,
    LabelWidth: 48,
})
```
