---
title: Dropdown Menu
description: An action menu positioned beside its trigger, with controlled selection.
---

A dropdown menu hangs off a trigger: the trigger stays where it is and the menu opens beside it. The page owns the open state and the checked or chosen values, so a menu item can change application state directly.

## Account menu

```go
trigger := ui.Button("Account").Outline()
if trigger.Clicked() {
    m.open = !m.open
}
menu.Label("skyler@example.com")
menu.Item("Profile").Keys(ui.Primary|ui.Shift, "P")
if menu.Item("Compact mode").Checked(m.compact).Clicked() {
    m.compact = !m.compact
}
menu.Item("Sign out").Destructive()
```

## Selection state

`Checked` items are switches the page keeps; `Chosen` items are one-of-many; a submenu holds a second level without leaving the menu.

```go
menu.Separator()
menu.Item("Team").Sub(func(sub *ui.MenuItems) {
    sub.Item("Invite").Keys(ui.Primary, "I")
})
```

## Closing

The open bool belongs to the page: the menu closes on item activation or a click outside, and the page decides whether an item keeps it open.
