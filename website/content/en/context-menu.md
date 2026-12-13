---
title: Context Menu
description: A pointer-positioned menu with actions, shortcuts, submenus and checked items.
---

A context menu opens where the reader pressed the secondary button. The page supplies the position and the item tree; the menu draws the actions, the shortcuts, the separators and the submenus, and reports which item was chosen.

## File actions

```go
menu.Item("Open").Keys(ui.Primary, "O")
if menu.Item("Show details").Checked(m.showDetails).Clicked() {
    m.showDetails = !m.showDetails
}
menu.Sub("Open with", func(sub *ui.MenuItems) {})
```

## Checked, radio and disabled items

`Checked` marks a toggle, `Chosen` a radio choice, and `Disabled` keeps the item visible and unreachable. `Destructive` colours an item that removes something.

```go
menu.Label("Sort by")
if menu.Item("Name").Chosen(m.sort == 0).Clicked() {
    m.sort = 0
}
menu.Item("Unavailable action").Disabled(true)
```

## Positioning

The caller decides where the menu opens, usually from the pointer event. The menu never anchors itself to a control; that is what the dropdown menu is for.
