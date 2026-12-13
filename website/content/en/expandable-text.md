---
title: Expandable Text
description: Long copy that opens to its full length, with copy support.
---

Expandable text keeps a paragraph short until the reader asks for the rest. `Rows` sets the collapsed height; the More control expands it and Less collapses it again, without reflowing the rest of the page on its own.

## Expand and collapse

```go
m.about = typography.New()
m.about.View(m.description, typography.Spec{Rows: 3, Expandable: true, Copyable: true}).FillWidth()
```

## Copy

`Copyable` adds the copy button and reports `Copied` after the text reaches the clipboard; the page decides what to show then.

```go
if m.about.Copied() {
    m.showToast("Copied")
}
```
