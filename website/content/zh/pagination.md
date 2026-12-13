---
title: 分页
description: 当前页由调用方持有的紧凑分页控件。
---

分页逐页浏览结果集。当前页属于页面：控件绘制上一页/下一页、页码、总数、跳页与每页条数，并报告激活的是哪一个。

## 页码导航

```go
items := []ui.PaginationItem{
    {ID: previous, Label: "上一页", Kind: ui.PaginationPrevious, Disabled: page == 1},
    {ID: page.At(0), Label: "1", Kind: ui.PaginationPage, Current: page == 1},
    {Kind: ui.PaginationEllipsis},
    {ID: page.At(4), Label: "8", Kind: ui.PaginationPage},
    {ID: next, Label: "下一页", Kind: ui.PaginationNext},
}
if id, ok := ui.Pagination(items).Chosen(); ok {
    m.apply(id)
}
```

## 总数与跳页

`State` 带 `PageSize` 与 `Total` 时自行排出页码窗口；`Jumper` 允许输入页码并保持在范围内。

```go
pager := pagination.State{PageSize: 20, Page: 6}
pagination.View("页码", &pager, pagination.Spec{Total: 235, ShowTotal: true, Jumper: true})
```

## 每页条数

`SizeOptions` 增加每页条数选择；改变时保持当前首行可见，而不是跳到结果的另一处。

## 边界

第一页禁用上一页，最后一页禁用下一页；省略号保留，读者仍能看出窗口位置。
