---
title: 树
description: 调用方扁平化层级、持有展开与选择状态的紧凑树。
---

树展示调用方已经扁平化的层级：每一行是一个行号，带层级以及是否是分组。树负责绘制展开箭头、选中和禁用状态；展开与选中行仍由页面保存。

## 可展开行

分组行切换自己的分支。调用方翻转一个标记并决定模型现在有几行；树只报告这次切换。

```go
demo.state.Node = demo.node
ui.Tree(&demo.state, rows, demo.label, demo.content).Height(float32(rows) * demo.height)
if i, ok := demo.state.Toggled(); ok && i == 0 {
    m.expanded = !m.expanded
}
```

## 选择

`Chosen` 报告读者激活的行，页面负责保存。选择是绘制行为，不是隐藏状态：调用方在 `node` 里标记选中行。

```go
node.Selected = demo.choose && demo.selected == int32(i-1)
if i, ok := demo.state.Chosen(); ok && i > 0 {
    m.selected = int32(i - 1)
}
```

## 禁用

禁用的树保留行、层级和标签，但分组不展开、行不可选。内容本身不需要为禁用做任何改动。

```go
demo.disabled = true
```
