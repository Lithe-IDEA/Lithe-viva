---
title: 列表行
description: 可交互的列表行，支持密度与表面变体。
---

列表行是列表中的一项：前置标记、标题加一行说明、尾部数值或操作。整行就是点击目标，所以点击落在任何位置都算，键盘焦点也只落一次。

## 可选择行

把命中区域绑在行上，选中状态由调用方保存。尾部文字说明结果，不必再加第二个控件。

```go
trailing := "打开"
if m.selected {
    trailing = "已选中"
}
row := ui.Row().FillWidth().Pad(12).Gap(12).Items(ui.Center).Hit(ui.ID(), "发布说明")
if m.selected {
    row = row.Background(ui.PageTheme().Hover)
}
row.Children(func() {
    ui.Row().Size(24, 24).Radius(6).Background(ui.PageTheme().Muted)
    ui.Column().Grow(1).Gap(2).Children(func() {
        ui.Text("发布说明").Bold()
        ui.Text("最新的运行时改动。").Muted()
    })
    ui.Text(trailing)
})
if row.Clicked() {
    m.selected = !m.selected
}
```

## 表面与密度

默认密度适合侧边栏和列表；`Pad(8)` 让行更紧凑，适合密集的目录。描边与弱化表面让单独一行也能读清。

```go
ui.Row().FillWidth().Pad(12).Gap(12).Items(ui.Center).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("描边")
        ui.Text("默认密度").Muted()
    })
    ui.Text("⌘1")
})
ui.Row().FillWidth().Pad(8).Gap(8).Items(ui.Center).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("弱化")
        ui.Text("紧凑密度").Muted()
    })
    ui.Text("⌘2")
})
```

## 禁用

禁用的行保留标题和尾部值，但不响应点击，也不进入焦点顺序。

```go
ui.Row().FillWidth().Pad(6).Gap(6).Items(ui.Center).Disabled(true).Children(func() {
    ui.Column().Grow(1).Children(func() {
        ui.Text("禁用")
    })
    ui.Text("不可用").Muted()
})
```
