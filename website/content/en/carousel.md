---
title: Carousel
description: A clipped viewport whose index and offset the application owns.
---

A carousel shows one slide at a time through a clipped viewport. The previous and next buttons only change the caller's index; the offset between slides is animation the page can drive itself.

## Horizontal

`ItemCount`, `Index` and the slide painter are the model. Buttons sit just outside the viewport, so the view keeps a margin from the page edge.

```go
demo.view.ItemCount = 3
demo.view.Index = int(m.index)
demo.view.Orientation = carousel.Horizontal
demo.view.PreviousID, demo.view.NextID = previous, next
carousel.View("Carousel", &demo.view).FillWidth().Height(200).MarginX(32)
```

## Vertical

`Orientation` switches the content axis; the same geometry, ids and offset model apply, so a narrow panel can scroll slides vertically.

```go
demo.view.Orientation = carousel.Vertical
carousel.View("Carousel", &demo.view).FillWidth().Height(180).MarginY(44).MarginX(32)
```

## Offset

`Offset` is how far the viewport has moved between two slides. The page advances it from its animation frame, which is why the carousel never starts a timer of its own.

```go
demo.view.Offset = m.offset
demo.view.Extent = m.extent
```
