---
title: Code Diff
description: An aligned two-pane comparison with native editing on the right.
---

A code diff shows two versions line by line with the changes marked: local additions in green, removed server content in red, and the line numbers kept aligned between panes. The right pane can stay editable, so the page can fix a conflict in place.

## Two panes

```go
m.diff.Snapshot.Server = server
m.diff.Snapshot.Local = local
ui.Column().Height(320).Children(func() {
    codeeditor.View("server.conf", &m.diff).FillWidth()
})
```

## Alignment

Rows stay aligned even when one side has more lines: an empty row holds the space, which is what makes the diff readable at a glance.
