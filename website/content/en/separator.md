---
title: Separator
description: Horizontal and vertical rules that group content.
---

A separator is one hairline that says where a group ends. Use it between rows that belong to one setting block, or between compact metrics in a strip; do not use it as decoration around every element.

## Horizontal

A rule between settings rows. The last row drops the rule, so the block ends without a trailing line.

```go
rows := [...]string{"Profile", "Notifications", "Appearance"}
for index, label := range rows {
    ui.Text(label)
    if index < len(rows)-1 {
        ui.Divider()
    }
}
```

## Vertical

Inside a strip, `MarginY` keeps the rule away from the strip's edges and the metrics stay centered in their cells.

```go
ui.Row().Height(96).Children(func() {
    for index, label := range labels {
        ui.Column().Grow(1).Basis(0).Center().Children(func() {
            ui.Text(label)
        })
        if index < len(labels)-1 {
            ui.Divider().MarginY(20)
        }
    }
})
```
