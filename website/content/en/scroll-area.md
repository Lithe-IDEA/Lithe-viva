---
title: Scroll Area
description: Clipped content with native scrollbar geometry and a caller-owned offset.
---

A scroll area clips content larger than its viewport and gives the reader native scrollbars. The offset belongs to the page, so the same value drives the scrollbar, the content position and anything else that depends on where the reader is.

## Vertical

```go
scroll := ui.Scroll().Height(220).Scrollbars().
    Hit(viewport, "Scrollable activity").
    ScrollbarIDs(verticalBar, horizontalBar)
```

## Both axes

`Sideways()` adds the horizontal bar; the content width can then exceed the viewport and both offsets update.

```go
scroll = scroll.Sideways()
```

## Offsets

Read the offset from the scroll state after painting; write it back when the page restores a position. The control never keeps a private scroll offset.
