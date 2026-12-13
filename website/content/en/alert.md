---
title: Alert
description: An inline notice with a status icon, title, description and optional action.
---

An alert reports something about the current page: a save, a changed host key, an offline state. It sits in the flow, not in an overlay, so the reader never loses the context the message is about.

## Description

The plain notice carries a title and a description. Use it for information that is worth reading but not blocking.

```go
alert.View(alert.Spec{
    Title: "Sync complete",
    Description: "All local changes are safely on disk.",
}).FillWidth()
```

## Status

`StatusSuccess`, `Warning` and `Danger` take their colours from the theme, so the same notice reads correctly in light and dark.

```go
alert.View(alert.Spec{
    Status: ui.StatusDanger,
    Title: "Unable to delete project",
    Description: "Remove any release configurations that still use this project first.",
}).FillWidth()
```

## Actions, closing and banner

`Action` adds a button, `Closable` adds the close control, and `Banner` drops the radius and side borders for the top of a page.

```go
alert.View(alert.Spec{
    Status: ui.StatusWarning, Title: "Host key changed",
    Action: "Review", Closable: true, CloseLabel: "Close",
}).FillWidth()
alert.View(alert.Spec{
    Status: ui.StatusDanger, Title: "Offline: changes will sync later", Banner: true,
}).FillWidth()
```
