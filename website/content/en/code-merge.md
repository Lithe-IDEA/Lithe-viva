---
title: Code Merge
description: A three-pane comparison with an editable result and caller-owned actions.
---

A code merge puts the local version, the editable result and the incoming version side by side, so a conflict is resolved where it is visible. Accepting a side or rewriting the result is the page's action; the control reports which row changed.

## Three panes

```go
current := []string{"head", "local", "tail"}
incoming := []string{"head", "remote", "tail"}
type mergeRow struct {
    CurrentLine, ResultLine, IncomingLine int
    CurrentChanged, IncomingChanged       bool
}
rows := []mergeRow{
    {CurrentLine: 0, ResultLine: 0, IncomingLine: 0},
    {CurrentLine: 1, ResultLine: 1, IncomingLine: 1, CurrentChanged: true},
    {CurrentLine: 2, ResultLine: 2, IncomingLine: 2},
}
```

## Resolving

The result pane is an editor the page binds; accepting Incoming or editing the line are the same kind of change, and the page decides when the conflict is resolved.
