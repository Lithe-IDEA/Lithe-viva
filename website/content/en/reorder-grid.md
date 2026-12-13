---
title: Reorder Grid
description: A card grid the reader reorders by dragging, or with the keyboard.
---

Reorder grid keeps a set of cards in one order and lets the reader change it. Dragging a card over another swaps their places; the layout reports the dragged and target items by the caller's own identities.

## Cards

```go
reordergrid.View("Host order", &m.grid).FillWidth().Height(220)
```

## Order

The grid owns the geometry and the drag, not the data: keep the order in the page's model and apply the reported move to it. The keyboard moves a focused card with the same result as a drag, so the page needs only one move path.
