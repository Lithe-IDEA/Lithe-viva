---
title: Item
description: Interactive list rows with density and surface variants.
---

An item is one row in a list: a leading mark, a title with a line of detail, and a trailing value or action. The row is the click target, so the whole row responds and the keyboard focuses it once.

## Selectable row

Bind the row's hit and keep the selected flag in the caller. The row tints its surface while it is selected and the trailing text says what happened. The leading mark is a neutral media placeholder, not the selection indicator.

```go
trailing := "Open"
if m.selected {
    trailing = "Selected"
}
row := ui.Row().FillWidth().Pad(12).Gap(12).Items(ui.Center).Hit(ui.ID(), "Release notes")
if m.selected {
    row = row.Background(ui.PageTheme().Hover)
}
row.Children(func() {
    ui.Row().Size(24, 24).Radius(6).Background(ui.PageTheme().Muted)
    ui.Column().Grow(1).Gap(2).Children(func() {
        ui.Text("Release notes").Bold()
        ui.Text("Latest runtime changes.").Muted()
    })
    ui.Text(trailing)
})
if row.Clicked() {
    m.selected = !m.selected
}
```

## Surface and density

The default density fits a sidebar or a list; `Pad(8)` tightens a row for a dense table of contents. The outline and muted surfaces keep a row readable on its own.

```go
ui.Row().FillWidth().Pad(12).Gap(12).Items(ui.Center).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("Outline")
        ui.Text("Default density").Muted()
    })
    ui.Text("⌘1")
})
ui.Row().FillWidth().Pad(8).Gap(8).Items(ui.Center).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("Muted")
        ui.Text("Small density").Muted()
    })
    ui.Text("⌘2")
})
```

## Disabled

A disabled row keeps its title and trailing value visible but takes no clicks and leaves the focus order.

```go
ui.Row().FillWidth().Pad(6).Gap(6).Items(ui.Center).Disabled(true).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("Disabled")
    })
    ui.Text("Unavailable").Muted()
})
```
