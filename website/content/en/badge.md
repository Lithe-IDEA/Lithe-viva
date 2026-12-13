---
title: Badge
description: Status labels that size naturally to their content.
---

A badge shows a short status next to something else: a count, a state, a category. It is display only — it declares no click target, so a badge that needs to be actionable is a button or a tag instead.

## Content-sized

A badge measures its label instead of dividing the row, so `New`, `99+` and a word-length status can sit side by side without stretching.

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("New")
    ui.Badge("99+").Secondary()
    ui.Badge("Published").Outline()
})
```

## Variants

`Default`, `Secondary`, `Danger`, `Outline`, `Ghost` and `Link` cover the usual statuses. Pick by meaning, not by colour: a danger badge says the state is a problem.

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("Default")
    ui.Badge("Secondary").Secondary()
    ui.Badge("Danger").Danger()
    ui.Badge("Outline").Outline()
    ui.Badge("Ghost").Ghost()
    ui.Badge("Link").Link()
})
```

## Long labels

Long mixed Chinese and English labels keep their full text and wrap to the next row when the space runs out, rather than truncating.

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("In review").Secondary()
    ui.Badge("This is a long status label").Outline()
    ui.Badge("Viva native component · Published")
})
```
