---
title: 对话框
description: 具备真实开关、确认、取消与关闭语义的模态窗口。
---

对话框为一项任务接管窗口并返回决定。它限制焦点，在确认、取消、关闭按钮或 Escape 时结束，并报告是哪条路径；打开状态与结果由页面保存。

## 打开

```go
if ui.Button("打开对话框").Hit(dialogOpen, "打开对话框").Clicked() {
    m.open = true
}
ui.Text(m.result).Muted()
```

## 确认与取消

页脚声明两个答案；各自用不同的结果字符串关闭对话框，页面因此能展示发生了什么。

```go
if ui.Button("取消").Hit(dialogCancel, "取消").Outline().Clicked() {
    m.close("已取消")
}
if ui.Button("确认").Hit(dialogConfirm, "确认").Clicked() {
    m.close("已确认")
}
```

## 危险操作

危险确认使用 danger 变体，并在说明里讲清不可撤销的部分；是否危险由页面决定，对话框从不替页面判断。

```go
confirm := ui.Button("确认").Hit(dialogConfirm, "确认")
if m.destructive {
    confirm.Danger()
}
```
