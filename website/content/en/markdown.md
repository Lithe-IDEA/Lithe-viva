---
title: Markdown
description: Parsed and typeset Markdown for chat answers and notes.
---

Markdown turns a stream of text into headings, lists, quotes, code and tables without hand-building each block. It is the right component for assistant answers and notes; use plain text where the content is only a line.

## Answer

Headings, bold and inline code, nested lists, quotes and links are laid out at the page's text size.

```go
m.view.Source = answer
m.view.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM}
markdown.View("Incoming answer", &m.view).FillWidth()
```

## Blocks and tables

Fenced code wraps inside its cell and reserves room for a copy button; table columns take their width from the content or from the space available.

```go
m.view.Source = blocks
m.view.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM, CodeInset: 28}
markdown.View("Blocks and tables", &m.view).FillWidth()
```

## Still arriving

Text that arrives in fragments can be laid out before it is complete: unclosed emphasis and fences stay literal instead of swallowing the rest of the document.

```go
m.partialView.Source = partial
m.partialView.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM}
markdown.View("Incoming answer", &m.partialView).FillWidth().Height(420)
```
