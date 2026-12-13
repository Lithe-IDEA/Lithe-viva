---
title: Input OTP
description: Grouped verification-code slots with selection, composition and a caret snapshot.
---

An input OTP collects a short numeric code into separate slots. Typing advances, backspace deletes, the arrows and a click move the active slot; on the desktop the platform text service owns the caret and the input method.

## Six digits

`Value` holds the code, `ActiveSlot` says where the caret is, and `Focused`/`ShowCaret` show the state without a live text service.

```go
view.Value(code).Focused().ShowCaret().ActiveSlot(m.slot)
view.View("Verification code")
```

## States

`Invalid` marks the code as rejected; `Select` and `Composition` show a selection and an input-method composition inside the slots.

```go
view.Value(code).Invalid().Focused().
    ActiveSlot(0).Select(1, 3).Composition(3, 5)
```

## Editing

With a text service attached, `Editable` connects the slots to one editor: digits only, six at most, and the arrows move between slots.

```go
view.Editable()
view.Bind(&m.field, m.editor)
```
