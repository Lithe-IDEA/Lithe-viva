---
title: Dock
description: "A docked layout: side panel, main area and bottom strip in one frame."
---

A dock arranges application chrome: a navigator on the left, the main work area, and a strip below or beside it. The layout is ordinary rows and columns the page composes; the component supplies the frame and the spacing, not a fixed set of panes.

## Layout

```go
ui.Column().Height(200).Gap(8).Children(func() {
    ui.Row().Grow(1).Gap(8).Children(func() {
        ui.Column().Width(64).Background(ui.PageTheme().Muted).Children(func() {
            ui.Text("Navigator")
        })
        ui.Column().Grow(1).Basis(0).Gap(8).Children(func() {
            ui.Row().Grow(1).Gap(8).Children(func() {
                ui.Column().Grow(1).Basis(0).Background(ui.PageTheme().Card)
                ui.Column().Width(180).Background(ui.PageTheme().Muted)
            })
        })
    })
})
```

## Resizing the panes

Give the panes explicit widths or `Basis(0)` shares. A dock that expects the reader to drag separators should use the column resize primitive rather than hand-rolling hit testing.
