---
title: 切换按钮
description: 紧凑的双态操作，激活位由调用方保存。
---

切换按钮保持按下或弹起，这个状态位归调用方所有。它适合立即生效的格式和视图选项，不适合还需要确认步骤的选择。

## 格式开关

每个切换按钮保存自己的状态位，按下 B 不会清掉 I。

```go
ui.Row().Gap(12).Children(func() {
    ui.Toggle(&m.bold, "B").Outline()
    ui.Toggle(&m.italic, "I").Outline()
    ui.Toggle(&m.underline, "U").Outline()
})
ui.Text("每个按钮独立保存激活位。").Muted()
```

## 尺寸

尺寸是链式选项；不指定就是 `Medium`，能和输入框、按钮对齐。

```go
ui.Row().Gap(16).Items(ui.Center).Children(func() {
    ui.Toggle(&m.small, "Small").Small()
    ui.Toggle(&m.large, "Large").Large().Outline()
})
```

## 校验与禁用

`Invalid` 标出需要留意的值；`Disabled` 保留显示但阻止修改。两者都不会隐藏标签。

```go
m.invalid = true
ui.Row().Gap(16).Children(func() {
    ui.Toggle(&m.invalid, "Invalid").Outline().Invalid(true)
    ui.Toggle(&m.disabled, "Disabled").Outline().Disabled(true)
})
```
