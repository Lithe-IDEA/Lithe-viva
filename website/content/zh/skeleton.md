---
title: 骨架屏
description: 不启动计时器的静态加载占位。
---

骨架屏代表仍在加载的内容，让真实内容到达时布局不跳动。它刻意保持静态：尺寸和不透明度都是显式给出的，组件不会启动动画。

## 内容占位

一个标题块加三条逐渐变短的文本行，读起来就是一段即将出现的正文。

```go
demo.title.Reset().Block().Size(236, 22).Opacity(1)
demo.line1.Reset().Text().Size(236, 14).Radius(4).Opacity(1)
skeleton.View("标题行", &demo.title)
```

## 资料卡

圆形头像、姓名行和账号行，为一行即将成为某个人的列表项占位。

```go
demo.avatar.Reset().Circle().Size(56, 56).Opacity(1)
demo.name.Reset().Block().Size(172, 16).Opacity(1)
demo.handle.Reset().Text().Size(118, 12).Opacity(1)
```

## 显式不透明度

不透明度是页面写下的值，不是等待的脉动。100%、75%、50%、75% 四行展示主题表面能承载的范围。

```go
for index, opacity := range [...]float32{1, 0.75, 0.5, 0.75} {
    demo.opacity[index].Reset().Text().Size(236, 20).Radius(5).Opacity(opacity)
}
```
