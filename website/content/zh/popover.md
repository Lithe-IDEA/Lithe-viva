---
title: 浮层
description: 锚定、可关闭、不启动后台工作的面板。
---

浮层在触发它的控件旁打开，读者用完就关闭。它不是对话框：焦点不被困住，页面仍然可用，浮层也不会启动计时器或后台任务来决定何时关闭。

## 锚定面板

```go
trigger := ui.Button("打开详情").Outline().Hit(triggerID, "打开详情")
ui.Popover(trigger, &m.open, ui.PopoverSpec{
    Title: "原生表面",
    Description: "在当前视口内夹取，不使用计时器。",
    Scope: scope, DismissID: dismiss,
}, m.body)
```

## 自定义内容

正文由页面提供，所以浮层里可以放开关或短表单；`DismissID` 让 Escape 与遮罩在两种情况下行为一致。

```go
if ui.Button(status).Secondary().Hit(actionID, status).Clicked() {
    m.enabled = !m.enabled
}
```

## 选哪种浮层

浮层用于读者要在其中操作、需要保持打开的面板；提示用于标签；页面背后不能被使用时用对话框。
