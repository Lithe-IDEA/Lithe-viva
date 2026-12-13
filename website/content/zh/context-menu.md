---
title: 上下文菜单
description: 按指针位置打开的菜单，支持动作、快捷键、子菜单与勾选项。
---

上下文菜单在读者按下次要按钮的位置打开。位置与菜单项树由页面给出；菜单负责绘制动作、快捷键、分隔线与子菜单，并报告选中了哪一项。

## 文件操作

```go
menu.Item("打开").Keys(ui.Primary, "O")
if menu.Item("显示详情").Checked(m.showDetails).Clicked() {
    m.showDetails = !m.showDetails
}
menu.Sub("打开方式", func(sub *ui.MenuItems) {})
```

## 勾选、单选与禁用

`Checked` 标记开关，`Chosen` 标记单选，`Disabled` 保留条目可见但不可达。`Destructive` 给会删除东西的条目上色。

```go
menu.Label("排序方式")
if menu.Item("名称").Chosen(m.sort == 0).Clicked() {
    m.sort = 0
}
menu.Item("不可用操作").Disabled(true)
```

## 定位

菜单在哪打开由调用方决定，通常来自指针事件。菜单不会自己锚定到控件；那是下拉菜单的职责。
