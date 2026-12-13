---
title: 警告对话框
description: 需要明确确认或取消的模态警告。
---

警告对话框打断流程，要求读者做一个不能跳过的决定：危险操作、替换、不可撤销的更改。它把焦点留在对话框内，只在自身动作后关闭，并报告是哪一种。

## 删除确认

```go
ui.AlertDialog(&m.open, ui.AlertDialogSpec{
    Title: "永久删除这个项目？",
    Description: "此操作无法撤销，本地数据将被移除。",
    ActionLabel: "删除", CancelLabel: "取消",
    ActionVariant: ui.ButtonDanger,
})
```

## 带媒体的对话框

决定需要上下文时，小尺寸对话框可以带媒体区，直接展示要改变的对象，而不是描述它。

```go
dialog := ui.Dialog(ui.DialogSpec{
    Title: "替换头像？",
    Description: "当前头像将立即被新的本地图片替换。",
    Width: 320, NoClose: true,
})
dialog.Body(m.declareBody)
dialog.Footer(m.declareFooter)
```

## 两者怎么选

警告对话框只问一个问题、两个答案。需要表单、多个选项或滚动的场景用普通对话框。
