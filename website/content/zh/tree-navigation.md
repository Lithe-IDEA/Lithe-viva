---
title: 树导航
description: 为「行由应用持有、展开状态也由应用持有」的树提供键盘导航。
---

树的行模型是扁平的：每一行知道自己的层级以及是否是分支。导航是对可见行的纯函数，所以页面可以在任意按键处理里调用它，展开状态仍由自己保存。

## 在树中移动

`NavigateTree` 接收可见行、当前行和按键，返回下一行以及它执行的动作：展开、收起或移动。

```go
items := []ui.TreeNavigationItem{
    {Branch: true, Expanded: m.expanded},
    {Depth: 1}, {Depth: 1}, {Depth: 1},
}
visible := items[:1]
if m.expanded {
    visible = items[:]
}
next, action, handled := ui.NavigateTree(visible, m.selected, m.key, len(items))
if handled {
    switch action {
    case ui.TreeNavigationExpand:
        m.expanded = true
    case ui.TreeNavigationCollapse:
        m.expanded = false
    }
    m.selected = next
}
```

## 焦点

返回的是模型索引；`demo.state.RowID(next)` 给出要聚焦的命中区域。焦点必须可见：树用焦点环标出当前行，而不是再加一个选中态。

```go
return gfx.EventResult{Focus: m.tree.RowID(next), FocusVisible: true, Handled: true, Repaint: true}
```
