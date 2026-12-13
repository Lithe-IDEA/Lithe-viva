---
title: Result
description: A task result page with a large status icon, title, description and next actions.
---

A result page ends a flow: it says whether the work succeeded and what the reader can do next. The status chooses the icon and the colour; the actions area holds the page's buttons.

## Success

A success result confirms the outcome in one line and keeps the detail short — the reader already knows what they asked for.

```go
result.View(result.Spec{
    Status: ui.StatusSuccess,
    Title: "Key imported",
    Description: "The key is now in your vault.",
}, m.actions).FillWidth()
```

## Failure and warning

The same page with `StatusDanger` or `StatusWarning` explains what failed and offers the next step, usually a retry.

```go
result.View(result.Spec{
    Status: ui.StatusDanger,
    Title: "Import failed",
    Description: "The file is not a private key.",
}, m.actions).FillWidth()
```
