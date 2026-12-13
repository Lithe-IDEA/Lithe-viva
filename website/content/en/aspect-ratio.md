---
title: Aspect Ratio
description: A stable content ratio across container widths.
---

An aspect ratio box derives its height from the width the layout gives it, so a preview keeps 16:9 in a narrow column and in a wide one. The content is ordinary page children, not a separate component.

## 16:9 preview

Give the box its ratio once and let the layout decide the width; the height follows.

```go
box.Ratio(16, 9)
aspectratio.View("Release preview", &box, func() {
    ui.Column().Center().Background(theme.Muted).Children(func() {
        ui.Text("16:9 preview").Muted()
    })
}).FillWidth().MaxWidth(480)
```

## Square cover

The same API takes 1:1; there is no separate constructor per ratio.

```go
box.Ratio(1, 1)
aspectratio.View("Cover", &box, func() { /* cover content */ }).FillWidth().MaxWidth(240)
```
