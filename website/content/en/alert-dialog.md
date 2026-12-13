---
title: Alert Dialog
description: A modal warning that needs an explicit confirm or cancel.
---

An alert dialog interrupts the flow for a decision the reader cannot skip: a destructive action, a replacement, a change that cannot be undone. It keeps focus inside the dialog, closes only on one of its own actions, and reports which one happened.

## Delete confirmation

```go
ui.AlertDialog(&m.open, ui.AlertDialogSpec{
    Title: "Permanently delete this project?",
    Description: "This cannot be undone. Local data will be removed.",
    ActionLabel: "Delete", CancelLabel: "Cancel",
    ActionVariant: ui.ButtonDanger,
})
```

## Media dialog

When the decision needs context, a small dialog with a media slot shows the thing being changed instead of describing it.

```go
dialog := ui.Dialog(ui.DialogSpec{
    Title: "Replace avatar?",
    Description: "The current avatar is replaced immediately with the new local image.",
    Width: 320, NoClose: true,
})
dialog.Body(m.declareBody)
dialog.Footer(m.declareFooter)
```

## Choosing between the two

An alert dialog asks one question with two answers. Anything that needs a form, several options or scrolling is a regular dialog.
