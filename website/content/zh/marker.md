---
title: 标记
description: 用于分组和时间线的轻量元数据标记。
---

标记给内容里的某个位置贴上说明：什么时候更新、来自哪个发布通道、现在在做什么。它比标题轻，比卡片窄。

## 元数据

最常见的标记把图标和一句短说明放在一行。图标为 nil 时不画，所以纯文字标记是同一个调用。

```go
m.marker.Reset().Icon(m.clockIcon).Label("2 分钟前更新")
m.marker.View("2 分钟前更新")
```

## 分隔与边框

`Separator` 把标签居中放在两条横线之间，用作时间线分隔。`Border` 在标记下方画一条线，表示这里开始一个新段落。

```go
m.markers[1].Reset().Separator().Label("2026 年 10 月")
m.markers[1].View("2026 年 10 月")
m.markers[2].Reset().Border().Icon(m.clockIcon).Label("发布通道")
m.markers[2].View("发布通道")
```

## 进行中

`Progress` 用旋转指示器替代图标。相位和下一帧都由调用方负责，标记本身不会启动计时器。

```go
m.marker.Reset().Progress(m.phase).Label("思考中")
m.marker.View("思考中")
```
