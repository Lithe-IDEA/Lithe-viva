---
title: Single Select
description: A page select with a caller-owned value, optional creation and a disabled form.
---

A single select chooses one value from a list or creates a new one. The value is the page's string; the control closes after a choice, supports clearing, and turns inert when the form is read-only.

## Select and create

`AllowCreate` lets the reader type a new name and press Enter; `Placeholder` doubles as the hint for that input.

```go
selection := components.SingleSelectState{AllowCreate: true}
ui.Select(&m.group, groups, nil).
    Label("Group").Placeholder("Select or create a group").FillWidth()
```

## Disabled

`Disabled(true)` keeps the current value visible and refuses both typing and choosing.

```go
ui.Select(&m.locked, groups, nil).Label("Group").Disabled(true).FillWidth()
```
