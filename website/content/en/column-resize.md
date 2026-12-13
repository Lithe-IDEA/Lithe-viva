---
title: Column Resize
description: Columns whose dividers drag to resize a pair and double-click to fit.
---

Column resize lets the reader set the widths of a table-like row. Dragging a divider moves the boundary between two columns; double-clicking it fits the left column to its content. Widths stay in the page's slice.

## Widths

```go
m.columns.Widths = m.columnWidths
columnresize.View("File list", &m.columns).FillWidth().Height(180)
```

## Resizing

Only the divider is a hit, so a click inside a cell never starts a resize. Keep a minimum width in the model: a column dragged to zero cannot be grabbed again.
