---
title: Input Group
description: An input snapshot combined with text, buttons, keycaps and other add-on slots.
---

An input group puts fixed parts around a text field: a protocol prefix, a clear button, a keycap hint, a loading spinner. The field stays a page `ui.Field`; the group only composes the slots around it.

## Domain

```go
group := inputgroup.New(&m.field).
    FieldID(id).
    Placeholder("project-name").
    Prefix("https://").
    Action(clearID, crossIcon, "Clear domain", m.clear)
group.View("Project domain").FillWidth()
```

## Block add-ons

`Multiline` gives a taller field, `BlockStart` adds a block-level label and `BlockKbd` a keycap hint — the parts that do not fit inline.

```go
group := inputgroup.New(&m.field).Multiline().
    BlockStart("Release description").BlockKbd("⌘↵")
```

## Buttons and loading

`Action` adds a compact icon button (password reveal), and `Spinner` shows progress in an add-on slot while work runs.

```go
group := inputgroup.New(&m.field).
    Action(revealID, eyeIcon, "Show password", m.reveal).
    Small()
```

## States

A disabled snapshot keeps the group's structure and removes interaction; an invalid field marks the whole group without moving the add-ons.
