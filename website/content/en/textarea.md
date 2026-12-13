---
title: Textarea
description: A multi-line text area whose editing state the caller keeps.
---

A textarea edits several lines with the platform's own text service: wrapping, the caret, selection and input-method composition all come from the text system, while the value and the field state stay with the page.

## Project description

```go
ui.TextArea(&m.notes, "Project description", "").Height(142)
```

## Auto grow

`AutoGrow` sizes the box from its own rows and caps the height at five rows; past that the text scrolls inside the box and the caret stays visible.

```go
ui.TextArea(&m.notes, "Project description", "").AutoGrow(5)
```

## Selection and composition

The snapshot form shows a selection, a caret and an input-method composition at once — which an editable field cannot do, because an editor's selection always lies inside its composition.

```go
components.PaintTextarea(canvas, theme, field.Rect(), components.TextareaSnapshot{
    ID: id, Value: value, DisplayValue: value, ReadOnly: true,
    Focused: true, ShowCaret: true, Caret: caret,
    SelectionStart: 0, SelectionEnd: 6,
    CompositionStart: caret + 1, CompositionEnd: len(value),
})
```

## States

The same `ui.Field` carries the invalid, read-only and disabled looks; the missing editor is what makes a field read-only, not a separate widget.
