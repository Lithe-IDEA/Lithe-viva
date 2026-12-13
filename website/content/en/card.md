---
title: Card
description: A shared surface and spacing around content the caller lays out.
---

A card gives content a surface: a title, a description, a body and a footer. The page owns what goes inside, so the same card holds a project summary, a form or a list.

## Medium

The default size carries a title, a description, the page's body and a bordered footer.

```go
card.View(card.Spec{
    Title: "Native preview",
    Description: "Keeps scene nodes and repaints only when content changes.",
    FooterBorder: true, Footer: m.footer,
}, m.body).FillWidth()
```

## Compact

`Size: card.Small` tightens the padding and the gaps for a dense column; the structure stays the same.

```go
card.View(card.Spec{
    Title: "Compact preview", Size: card.Small,
    FooterBorder: true, Footer: m.footer,
}, m.body).FillWidth()
```
