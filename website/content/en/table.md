---
title: Table
description: A compact, selectable native data table.
---

A table shows rows of records under fixed columns. The page owns the data and the selection; the table lays the columns out, sizes them, paints the header, the footer and the checkboxes.

## Rows and columns

`TableRows` is one slice per column; `Columns` sets the title, a width and the alignment. A zero width lets the column take the space that is left.

```go
bills := ui.TableRows{
    {"Design system", "Paid", "¥ 2,400"},
    {"Desktop build", "Processing", "¥ 860"},
    {"Desktop audit", "Unpaid", "¥ 1,280"},
}
columns := []style.TableColumn{
    {Title: "Item", Width: 112, Alignment: style.TableAlignLeft},
    {Title: "Status", Width: 88, Alignment: style.TableAlignCenter},
    {Title: "Amount", Alignment: style.TableAlignRight},
}
ui.Table(&m.table, ui.TableSpec{Columns: columns, Source: &bills})
```

## Selection and checkboxes

`Selection` lets the reader pick rows with Shift and the primary modifier; `Checkboxes` adds a column that shows and edits the same selection. The header checkbox selects all, and reads as mixed when only some rows are chosen.

```go
ui.Table(&m.table, ui.TableSpec{
    Columns: columns, Source: &bills,
    Checkboxes: true, Selection: &m.chosen,
    SelectAllLabel: "Select all rows", SelectRowLabel: "Select row",
})
```

## Filtering

`Filterable` adds the funnel button to a column's header; `Filtered` says the column is filtered, and `FilterClicked` reports which column asked for its menu.

```go
columns[1].Filterable, columns[1].Filtered = true, m.statusFiltered
if column, ok := table.FilterClicked(); ok {
    // open the page's own menu for that column
}
```

## Overflow

A cell that does not fit ends with an ellipsis. `FitHeadings` lets a fixed column grow until it at least holds its heading.

```go
ui.Table(&m.table, ui.TableSpec{Columns: columns, Source: &bills, FitHeadings: true})
```
