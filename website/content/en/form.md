---
title: Form
description: Field layout and explicit control semantics without a registry.
---

A form lays out fields and states their semantics directly: no schema, no registration, no hidden state object. Each field gets its label, description, message and error from the page, and the control is a page child.

## Account fields

```go
ui.FormField(form, "Username").Children(func() {
    ui.TextField(field, "Username", "", ui.WithID(formInput))
})
```

## Help messages

`Message` shows a neutral note under the field — availability, a hint, a server response that is not an error.

```go
form.Message = "Username is available."
```

## Validation

`Error` replaces the message and marks the control invalid at the same time; the reader sees the reason next to the control that rejected the value.

```go
form.Invalid = field.Invalid
form.Error = "Use at least three characters."
```
