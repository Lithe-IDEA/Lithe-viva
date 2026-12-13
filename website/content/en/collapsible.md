---
title: Collapsible
description: A single disclosure panel that expands to show its content.
---

A collapsible hides one block behind a header. It is for output or details that most readers do not need at first glance; when several panels belong together, use an accordion so opening one does not push the others away unpredictably.

## Expandable

`CollapsibleState.Open` is the page's state: the header toggles it, and the content is a function the page declares.

```go
m.panel.Open = m.open
ui.Collapsible(&m.panel, "3 build artifacts", func() {
    ui.Text("viva-darwin-arm64      3.8 MiB").Mono().Muted()
    ui.Text("viva-windows-amd64     4.1 MiB").Mono().Muted()
})
```

## Disabled

A disabled panel keeps its header readable and never opens; use it when the content is unavailable rather than merely collapsed.

```go
m.panel.Disabled = true
ui.Collapsible(&m.panel, "Disabled build artifacts", func() { /* never shown */ })
```
