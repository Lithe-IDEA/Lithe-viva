---
title: Field
description: "A structured field: label, description, error and a slot for the caller's control."
---

A field wraps one form control with everything a reader needs around it: the label, a description, the required mark and the error. The control itself is a child the page declares, so the same field can hold a text input today and a select tomorrow.

## Vertical

`ui.FormField` returns the slot; the page fills it with its own control.

```go
ui.FormField(form, "Work email").Children(func() {
    ui.TextField(email, "Work email", "", ui.WithID(fieldInput))
})
```

## Responsive orientation

`FieldResponsive` keeps the label above the control in a narrow column and moves it beside the control when there is room.

```go
form.Orientation = ui.FieldResponsive
```

## Invalid

Set `Invalid`, `Required` and `Error` on the same field state; the metadata and the control's own semantics stay in agreement.

```go
form.Invalid = field.Invalid
form.Required = true
form.Error = "Enter a valid work email."
```
