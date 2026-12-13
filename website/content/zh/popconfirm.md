---
title: 气泡确认
description: 锚定在触发器上的轻量行内确认。
---

气泡确认在小而可逆的动作前询问一次，不打开完整对话框。它锚定触发器，确认或取消后收起，并报告是哪一种，页面据此执行动作。

## 确认

```go
trigger := ui.Button("移除主机").Outline()
if trigger.Clicked() {
    m.pc.Open()
}
m.pc.View(trigger, popconfirm.Spec{
    Title: "移除 build-01？",
    Description: "主机及其保存的设置都会被删除。",
    OkLabel: "移除", CancelLabel: "取消", Danger: true,
})
if m.pc.Confirmed() {
    m.remove()
}
```

## 何时使用

用于读者已经按下的控件上的一个后续问题。需要多个字段或滚动的场景应该用对话框，而不是气泡确认。
