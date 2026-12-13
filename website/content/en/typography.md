---
title: Typography
description: Theme-driven text roles for documents and dense UI copy.
---

Typography names the text roles a doc-like surface uses: heading levels, lead and body copy, and the muted note. The role decides size, weight and colour, so a page never hand-picks a font size for body text.

## Hierarchy

H1 to H4 descend in size and weight. Use one H1 per page and let the rest of the hierarchy follow it, rather than choosing sizes per paragraph.

```go
ui.Text("Heading 1").FontSize(ui.PageTheme().Metrics.FontSizeL * 1.5).Weight(gfx.WeightBold)
ui.Text("Heading 2").FontSize(ui.PageTheme().Metrics.FontSizeL + 6).Weight(gfx.WeightSemibold)
ui.Text("Heading 3").FontSize(ui.PageTheme().Metrics.FontSizeL).Weight(gfx.WeightSemibold)
```

## Content roles

`Paragraph` wraps, `Text` does not. Lead, paragraph, large and small cover the body of a page; the role carries the wrapping behaviour too.

```go
ui.Paragraph("A complete type system for native desktop interfaces", 0).
    FontSize(ui.PageTheme().Metrics.FontSizeM + 7).Muted()
ui.Paragraph("Paragraph text uses the theme's font size and foreground color.", 0).
    FontSize(ui.PageTheme().Metrics.FontSizeM + 3)
```

## Emphasis and muted

Emphasis raises the weight; muted lowers the colour. A note is muted, not smaller, so a dense page keeps one type scale.

```go
ui.Text("Key results use a heavier weight.").
    FontSize(ui.PageTheme().Metrics.FontSizeM + 5).Weight(gfx.WeightSemibold)
ui.Text("Secondary notes use the theme's muted foreground.").
    FontSize(ui.PageTheme().Metrics.FontSizeM).Muted()
```
