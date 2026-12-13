---
title: Sonner
description: A notification stack whose lifecycle the caller manages.
---

A sonner shows several notifications as a stack: the newest in front, older ones folded behind it, and the whole stack opening when the pointer rests on it. Expiry and animation stay with the page.

## Single notification

```go
if !m.seeded {
    m.toaster.ShowAction("Project saved", "All local changes are written.", ui.ToastSuccess, "View")
    m.seeded = true
}
ui.Toasts(&m.toaster)
```

## Folded stack

Three notifications stack behind each other with a small offset; the count is visible without expanding.

## Expanded stack

`Expanded` keeps the stack open for a static page, as hovering does in an interactive one. The page sets it; the control does not decide.

```go
m.toaster.Expanded = true
```
