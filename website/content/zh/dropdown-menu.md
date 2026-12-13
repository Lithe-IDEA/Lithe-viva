---
title: 下拉菜单
description: 锚定在触发器旁的动作菜单，选择状态受控。
---

下拉菜单挂在触发器上：触发器留在原处，菜单在它旁边打开。打开状态与勾选/选中值都由页面持有，所以菜单项可以直接改变应用状态。

## 账户菜单

```go
trigger := ui.Button("账户").Outline()
if trigger.Clicked() {
    m.open = !m.open
}
menu.Label("skyler@example.com")
menu.Item("个人资料").Keys(ui.Primary|ui.Shift, "P")
if menu.Item("紧凑模式").Checked(m.compact).Clicked() {
    m.compact = !m.compact
}
menu.Item("退出登录").Destructive()
```

## 选择状态

`Checked` 条目是页面保存的开关；`Chosen` 条目是多选一；子菜单在不离开菜单的情况下提供第二层。

```go
menu.Separator()
menu.Item("团队").Sub(func(sub *ui.MenuItems) {
    sub.Item("邀请").Keys(ui.Primary, "I")
})
```

## 关闭

打开 bool 属于页面：菜单在条目激活或点击外部时关闭，是否保持展开由页面决定。
