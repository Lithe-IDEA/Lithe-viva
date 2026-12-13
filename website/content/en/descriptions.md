---
title: Descriptions
description: Key-value details laid out in columns, with borders, vertical labels and a compact size.
---

Descriptions shows the attributes of one thing: a host, an account, a build. Labels come first and values after; the layout decides how many pairs sit in a row.

## Details

`LabelWidth` aligns the labels into one column and `Columns` says how many pairs share a row. An item that needs more space takes several columns.

```go
descriptions.View("Host details", descriptions.Spec{
    Title: "Host details", Items: m.details, LabelWidth: 72,
}).FillWidth()
```

## Bordered

`Bordered` paints the table look with tinted label cells. Use it when the details are read as a record rather than as prose.

```go
descriptions.View("Host details", descriptions.Spec{
    Items: m.details, Columns: 2, Bordered: true, LabelWidth: 96,
}).FillWidth()
```

## Vertical and compact

`Vertical` puts each label above its value, and `Small` tightens the row. The vertical form fits narrow sidebars where a two-column table would wrap.

```go
descriptions.View("Host details", descriptions.Spec{
    Items: m.details, Vertical: true, Size: descriptions.Small,
}).FillWidth()
```
