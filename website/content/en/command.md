---
title: Command
description: A controlled command palette with a query, grouped results and keyboard hints.
---

A command palette takes a query and shows matching commands: the page filters, groups and marks results, and the control paints the input row, the group labels, the shortcuts and the empty state. It never searches on its own.

## Command search

```go
panel.Clear()
panel.Group("Suggestions")
panel.Results = append(panel.Results, command.Result{
    ID: item, Label: "Open workspace", Shortcut: "⌘O",
})
command.View("Command", panel).FillWidth().Height(270)
```

## Dialog size

A roomier row height for a palette presented as a dialog, with the selected row still caller state.

```go
panel.Results = append(panel.Results, command.Result{Kind: command.ResultSeparator})
```

## Empty results

`Empty` states that nothing matched instead of faking a list; the input row stays editable.

```go
panel.Empty("No commands found")
```
