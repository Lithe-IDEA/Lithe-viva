---
title: Menubar
description: A persistent menu bar with caller-built popup content.
---

A menubar sits at the top of a window and holds the application's menus: File, View, Help. The page describes each trigger and the items under it; the bar keeps the open menu, the keyboard traversal and the checkbox and destructive item semantics.

## File menu

```go
bar.Trigger(file, "File").
    Item(newWindow, "New window").Shortcut("⌘N").
    Item(showGrid, "Show grid").Checkbox(m.showGrid).
    Separator().
    Item(delete, "Delete workspace").Destructive()
```

## Item states

`Checkbox` reflects and toggles a page value; `Destructive` colours an item that removes something; a disabled bar keeps every trigger visible and inert.

```go
bar.Trigger(view, "View").Item(reload, "Reload")
```

## Open state

The open menu is caller state: the bar reports which trigger it opened, and the page can open one directly — which is what the item-state example does.
