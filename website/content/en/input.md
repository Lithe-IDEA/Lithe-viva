---
title: Input
description: A single-line text field backed by the platform text service.
---

An input edits one line of text. On the desktop the platform text service owns the caret, the selection and the input method, and the field connects to a Go editor only while it can be edited; a runner without a text service still renders the value and the states.

## Editing

`TextField` takes the value the page keeps, a label and a placeholder. The id names the hit that the text service focuses.

```go
// m.name starts as "Viva text input".
ui.TextField(&m.name, "Name", "Type in Chinese or English…")
```

## Placeholder

An empty value shows the placeholder; the label above the field says what the field is even before anything is typed.

```go
// m.name is empty.
ui.TextField(&m.name, "Name", "Type in Chinese or English…")
```

## Validation

Set `Invalid` when the current text does not satisfy the form. The message belongs next to the field, not inside the placeholder.

```go
m.email.Invalid = !strings.Contains(m.email.Text(), "@")
ui.TextField(&m.email, "Email", "name@example.com")
```

## Disabled and read-only

`Disabled` dims the field and takes it out of reach. `ReadOnly` keeps the ordinary look and lets the reader select and copy the text, but takes no edits.

```go
m.disabled.Disabled = true
ui.TextField(&m.disabled, "Disabled", "")
ui.TextField(&m.readOnly, "Read-only", "").ReadOnly(true)
```

## Radius and size

Radius and text size belong to the call, so one field can be a pill with larger text without changing its neighbours.

```go
ui.TextField(&m.pill, "Pill", "").FontSize(16).Radius(gfx.RadiusFull)
ui.TextField(&m.square, "Square", "").FontSize(12).Radius(2).ReadOnly(true)
```
