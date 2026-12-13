---
title: List
description: A virtualized list with multi-selection, pinned section headings, drag reordering and sideways scrolling.
---

A list renders rows the caller owns and only builds the ones on screen, so a long file list or log stays cheap. Selection, reordering and the pinned heading live in the list; the caller keeps the data and the selected keys.

## Rows

Rows are plain layout: a name that grows, a fixed size column and a fixed date column. `RowWidth` lets the header and the rows scroll sideways together.

```go
m.files.Key = func(i int) int { return files[i].ID }
m.files.Header = func(i int) bool { return files[i].Header }
m.files.Selection = &m.selection
m.files.RowWidth = 640
ui.List(&m.files, len(files), func(row ui.ListRow) {
    item := files[row.Index]
    if item.Header {
        row.Element.Height(32).PadX(8).Background(theme.Muted)
        ui.Text(item.Name).Bold()
        return
    }
    row.Element.Height(32).PadX(8).Gap(8).Items(ui.Center)
    ui.Text(item.Name).Grow(1).Ellipsis()
    ui.Text(item.Size).Width(90).TextEnd().Muted()
    ui.Text(item.Date).Width(150).TextEnd().Muted()
}).Label("Files").Grow(1)
```

## Selection

`Selection` is the caller's model; the list writes into it. `row.Selected()` tells the row whether to paint its selected surface.

```go
m.files.Selection = &m.selection
if row.Selected() {
    row.Element.Background(theme.Accent)
}
```

## Groups and reordering

`Header` marks a row as a section heading; the heading stays at the top while its rows scroll under it. `Reorder` turns a drag into a move over the caller's keys.

```go
m.files.Header = func(i int) bool { return files[i].Header }
m.files.Reorder = m.reorder
```
