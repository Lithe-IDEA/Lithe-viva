---
title: Segmented Control
description: A compact switch with stable option order and a caller-owned single choice.
---

A segmented control picks one of a few views. The options keep their order, the value is a string the page owns, and the arrows move the selection the same way in every layout.

## View mode

`ui.Choice` binds a string and a stable list; the value is what the page persists.

```go
views := []string{"List", "Board", "Timeline"}
ui.Choice(&m.view, views, nil)
```

## Disabled options

`DisabledOptions` takes indices out of reach; the arrows skip them so keyboard focus never lands on an unavailable view.

```go
ui.Choice(&m.view, views, nil).DisabledOptions([]int{2})
```

## Disabled control

`Disabled(true)` makes the whole control inert while it keeps showing the current value.

```go
ui.Choice(&m.lockedView, views, nil).Disabled(true)
```
