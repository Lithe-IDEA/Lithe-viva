---
title: Tag
description: Short labels with status colours, an outline, three sizes, a close button and a checkable form.
---

A tag labels one thing — an environment, a build, a category — and can be removed or toggled. Where a badge only reports a state, a tag can be part of the form: the caller removes it or flips its checked state.

## Status and outline

`ui.StatusSuccess`, `Warning` and `Danger` colour the tag by meaning. `Outlined` keeps the border and drops the fill when the tag should sit quietly in a table row.

```go
tag.View("success", tag.Spec{Status: ui.StatusSuccess})
tag.View("warning", tag.Spec{Status: ui.StatusWarning})
tag.View("danger", tag.Spec{Status: ui.StatusDanger})
tag.View("outlined", tag.Spec{Outlined: true})
```

## Closable and checkable

A closable tag reports `Closed`; the caller removes it from the model. A checkable tag is a switch: the caller keeps the checked value and flips it on `Toggled`.

```go
if tag.View("build-01", tag.Spec{Closable: true, CloseLabel: "Remove"}).Closed {
    // remove it from the caller's list
}
if tag.View("production", tag.Spec{Checkable: true, Checked: m.production}).Toggled {
    m.production = !m.production
}
```

## Sizes

`Small`, the default and `Large` scale the label, the icon and the close button together.

```go
tag.View("small", tag.Spec{Size: tag.Small, Closable: true})
tag.View("default", tag.Spec{Closable: true})
tag.View("large", tag.Spec{Size: tag.Large, Closable: true})
```
