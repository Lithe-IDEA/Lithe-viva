---
title: Tabs
description: Tab navigation whose selected index the caller keeps.
---

Tabs switch the content of one region. The selected index is the page's value; the control draws the strip, handles the arrows and returns which tab was chosen, and the page decides what to render below it.

## Segmented strip

```go
ui.Tabs(&m.tab, labels, m.tabLabel)
m.panel(theme, int(m.tab))
```

## Icons

`TabIcons` puts an icon on each tab without changing the hit order; icon and label centre as one block.

```go
ui.Tabs(&m.tab, labels, m.tabLabel).TabIcons(icon)
```

## Line variant

`Line` drops the surface and shows a two-pixel indicator under the active tab.

```go
strip := ui.Tabs(&m.tab, labels, m.tabLabel)
strip.Line()
```

## Vertical

`Vertical` stacks the tabs and puts the content beside them.

```go
ui.Tabs(&m.tab, labels, m.tabLabel).Line().Vertical()
```
