---
title: Sidebar
description: Desktop application navigation, surface variants and an icon-only collapsed state.
---

A sidebar is the application's rail: a title, groups of destinations, badges and the account row. It reports which item was chosen; the current page, the sub-item and whether it is collapsed are the page's values.

## Application navigation

```go
bar := ui.Sidebar().Reset().Title("Viva Studio").Standard().Fixed()
bar.Group("Workspace").
    Item(overviewID, "Overview").Icon("O").Badge("12").Active(m.page == 0).
    Item(componentsID, "Components").Icon("C").Active(m.page == 1)
rail := bar.View("Application navigation")
```

## Floating variant

`Floating` gives the rail its own surface and outline items, for an app that sits on a busy background.

```go
bar.Floating()
```

## Icon collapse

`IconCollapse` turns the rail into an icon bar; the page keeps the collapsed flag and swaps the label on the toggle.

```go
bar.IconCollapse()
collapsed := m.collapsed
```
