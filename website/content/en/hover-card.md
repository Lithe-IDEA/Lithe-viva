---
title: Hover Card
description: A delayed preview that opens on hover and lets the pointer enter its content.
---

A hover card previews something after the pointer rests on it: a profile, a link target, a definition. Unlike a tooltip it can be entered — the pointer moves into the card without it closing — and unlike a popover it needs no click.

## Profile preview

```go
ui.HoverCard("@viva-framework", &m.card)
m.card.Title = "Viva Framework"
m.card.Description = "Go-first, GPU-native desktop UI."
m.card.Side(hovercard.Bottom).Align(hovercard.Center)
```

## Sides

`Side` and `Align` choose the placement; `Right` suits an anchor at the start of a row, `Bottom` a trigger in a toolbar.

```go
m.card.Side(hovercard.Right)
```

## Disabled triggers

`Disabled(true)` keeps the anchor visible and never opens the preview, which is what an unavailable account link needs.

```go
m.card.Disabled(true)
```
