---
title: Navigation Menu
description: Top-level navigation with caller-owned open state and overlay links.
---

A navigation menu is the site-header pattern: top-level triggers that open a panel of links. It is not a menu bar — the items are links, not commands — and the open panel has its own content area with descriptions and values.

## Products

```go
nav.Trigger(products, "Products").Hint("Open product navigation")
nav.Link(docs, "Docs").Value("/docs")
nav.ContentLink(guide, "Getting started").
    Description("Build a native window and retained scene.").
    Value("/guide")
```

## Direct content

`DirectContent` opens the panel without a trigger indicator, for a header that always shows its links in the popup.

```go
nav.DirectContent = true
nav.Open = products
```

## Open state

The page keeps the open ID and reacts to the selected link; Escape closes through a stable dismiss ID, so focus returns where it started.
