---
title: Pagination
description: A compact pager whose current page the caller keeps.
---

Pagination moves through a result set a page at a time. The current page belongs to the page: the control draws the previous/next buttons, the page numbers, the total, the jumps and the per-page choice, and reports which one was activated.

## Page navigation

```go
items := []ui.PaginationItem{
    {ID: previous, Label: "Previous", Kind: ui.PaginationPrevious, Disabled: page == 1},
    {ID: page.At(0), Label: "1", Kind: ui.PaginationPage, Current: page == 1},
    {Kind: ui.PaginationEllipsis},
    {ID: page.At(4), Label: "8", Kind: ui.PaginationPage},
    {ID: next, Label: "Next", Kind: ui.PaginationNext},
}
if id, ok := ui.Pagination(items).Chosen(); ok {
    m.apply(id)
}
```

## Total and jump

`State` with `PageSize` and `Total` produces the page window itself; `Jumper` lets the reader type a page and keeps it inside the range.

```go
pager := pagination.State{PageSize: 20, Page: 6}
pagination.View("Pages", &pager, pagination.Spec{Total: 235, ShowTotal: true, Jumper: true})
```

## Rows per page

`SizeOptions` adds the chooser; changing it keeps the first visible row stable instead of jumping to a different part of the result.

## Boundaries

The first page disables Previous and the last disables Next; the ellipsis stays so the reader can still see where the window sits.
