---
title: Kbd
description: Keycaps and shortcut combinations that measure their own content.
---

A `Kbd` shows a key or a shortcut next to the action it runs. Keycaps size to their label, so long names like `⌥ Option` stay readable and the row never stretches.

## Shortcut

Pass the keys in the order they are pressed. Each one becomes its own cap, and the group keeps the spacing consistent with the surrounding text.

```go
ui.Text("Open the command palette").Muted()
ui.Kbd("⌘", "⇧", "P")
```

## Common keys

Single keys and long labels share the same cap metrics; wrap them in a flow so a narrow column can break the row.

```go
ui.Flow().Gap(10).Children(func() {
    ui.Kbd("Esc")
    ui.Kbd("Enter")
    ui.Kbd("Space")
    ui.Kbd("⌥ Option")
})
```
