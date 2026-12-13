---
title: 悬停图标
description: 停留后播放一次手势，不移动布局或命中区域。
---

悬停手势给图标一点确认感，而不把它变成按钮。指针停留后图标上浮再归位；文字标签、布局和命中区域保持原位。

## 手势

`BindIconHover` 接收调用方保存的状态和图标的 id；`Dwell` 是手势开始前指针需要停留的时长，`Span` 是上浮动画的时长。

```go
icon := ui.ID()
ui.Row().Gap(12).Items(ui.Center).Children(func() {
    ui.Icon(m.moreIcon).Size(24, 24).
        Hit(icon, "更多操作").
        BindIconHover(ui.BindIconHover(&m.iconHover, icon).
            Dwell(130 * time.Millisecond).Span(180 * time.Millisecond))
    ui.Text("悬停 → 上浮 → 归位")
})
```

## 规则

动画只移动图标本身。指针离开不会中断已经开始的手势；命中区域从不移动，因此上浮过程中的点击仍然落在这个图标上。
