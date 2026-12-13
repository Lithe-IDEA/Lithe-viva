---
title: Label
description: A field label with a required mark and a disabled state; clicking it focuses its control.
---

A label names the control under it. The association is what matters: clicking the label focuses the field, and the required mark belongs to the label rather than to the placeholder.

## Field label

`LabelFor` ties the text to the field's hit, so the label is a second way to reach the control.

```go
ui.Text("Work email").LabelFor(emailID)
ui.TextField(m.email, "Work email", "team@viva.dev", ui.WithID(emailID))
```

## Label states

`Required` appends the required mark; `Disabled` keeps the label readable while the control cannot be used.

```go
ui.Label("Display name")
ui.Label("Organization name").Required()
ui.Label("Disabled field").Required().Disabled(true)
```
