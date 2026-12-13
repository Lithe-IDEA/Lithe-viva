---
title: 宽高比
description: 在不同容器宽度下保持稳定的内容比例。
---

宽高比盒子根据布局给出的宽度推导高度，所以同一个预览在窄列和宽列里都保持 16:9。内容就是普通页面子节点，不是另一个组件。

## 16:9 预览

给盒子设置一次比例，宽度交给布局决定，高度随之推导。

```go
box.Ratio(16, 9)
aspectratio.View("发布预览", &box, func() {
    ui.Column().Center().Background(theme.Muted).Children(func() {
        ui.Text("16:9 预览").Muted()
    })
}).FillWidth().MaxWidth(480)
```

## 方形封面

同一个 API 换成 1:1；没有按比例单独设构造函数。

```go
box.Ratio(1, 1)
aspectratio.View("封面", &box, func() { /* 封面内容 */ }).FillWidth().MaxWidth(240)
```
