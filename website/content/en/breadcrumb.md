---
title: Breadcrumb
description: Hierarchical navigation with links, a collapsed middle and the current location.
---

A breadcrumb shows where the reader is and how to go back up. The links are the page's own actions; the last item is the current location and is not a link.

## Full path

Every level is visible while they fit beside each other.

```go
m.path.View("Location", breadcrumb.Spec{
    Items: m.places, MoreLabel: "More",
})
```

## Collapsed path

`Max` keeps that many items and puts the middle behind the "More" menu; the first and last stay visible so the hierarchy is still readable.

```go
m.path.View("Location", breadcrumb.Spec{
    Items: m.places, MoreLabel: "More", Max: 3,
})
```

## Selection

`Clicked` reports which level asked to navigate; the page decides what that means and updates the current location.

```go
if index, ok := m.path.Clicked(); ok {
    m.open(index)
}
```
