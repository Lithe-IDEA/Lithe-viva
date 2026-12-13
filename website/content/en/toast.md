---
title: Toast
description: A single notification snapshot with no hidden timer.
---

A toast reports something that just happened and then goes away. The page owns the toaster and the lifecycle: the toast never starts a timer or dismisses itself, so the same snapshot is easy to test and easy to keep visible until the reader acts.

## Success snapshot

```go
if !m.toastShown {
    m.toaster.ShowAction("Project saved", "Changes are safely written locally.", ui.ToastSuccess, "View")
    m.toastShown = true
}
ui.Toasts(&m.toaster)
```

## Semantic types

`ToastInfo`, `ToastWarning` and `ToastError` colour the notification by meaning. The action button can move to the next type, which is what the demo does.

```go
m.toaster.ShowAction("Update available", "Activate the action to see the next type.", ui.ToastInfo, "Switch")
```

## Swipe snapshots

`Swipe` takes an offset the page provides; the toaster paints it as given and interprets no gesture. Dismissing is still the page's call.
