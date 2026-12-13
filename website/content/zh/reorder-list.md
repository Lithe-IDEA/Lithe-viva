---
title: 排序列表
description: 通过手柄拖动、或用键盘排序的列表。
---

排序列表把普通列表变成有序列表。拖动手柄移动条目；方向键也能移动，Escape 取消尚未放下的拖动。顺序就是页面的切片，控件负责报告移动。

## 手柄

`Handle` 声明开始拖动的命中区域，行本身仍可被点击执行自己的操作。

```go
m.list.Key = func(i int) int { return i }
m.list.Reorder = m.move
m.list.Handle = m.handles
ui.List(&m.list, len(m.items), func(row ui.ListRow) {
    row.Element.Height(48).PadX(12).Gap(12).Items(ui.Center).Children(func() {
        ui.Icon(m.gripIcon).Size(16, 16).
            Hit(m.handles.At(row.Index), "排序 "+m.items[row.Index])
        ui.Text(m.items[row.Index]).Grow(1)
    })
}).Label("快捷键")
```

## 键盘

条目获得焦点后，方向键移动它；Escape 恢复到拖动开始时的顺序。
