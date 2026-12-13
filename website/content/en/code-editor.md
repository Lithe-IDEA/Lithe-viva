---
title: Code Editor
description: A monospace-grid code view with line numbers, bracket matching and find marks.
---

A code editor paints source on a character grid: every cell is one column, CJK takes two, and line numbers, the current line and bracket pairs are computed on that grid. Text and undo stay in the caller's `text.Editor`; the view only paints.

## Edit

```go
editor := text.NewEditor(source)
view.Paint(canvas, theme, bounds, components.CodeEditorSnapshot{
    ID: id, Value: editor.String(), Language: "go",
    LineNumbers: true, CurrentLine: true, MatchBrackets: true,
    TabWidth: 4,
})
```

## Soft wrap

`Wrap` folds long lines at word boundaries and numbers only the first row of each line; without it the view scrolls horizontally and follows the caret.

```go
snapshot.Wrap = true
```

## Find and replace

`PaintFindBar` draws the bar and declares its hits — query, options, count, previous/next, replace — while the page drives them with a `text/find.Session`.

```go
state.paintCodeEditorFindBar(canvas, theme, bounds, sample)
```

## Marks and selection

`Marks` draws find matches behind the text and highlights the current one; a multi-line selection adds half a cell at each line end so the newline looks selected too.
