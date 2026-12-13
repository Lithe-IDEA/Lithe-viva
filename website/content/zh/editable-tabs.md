---
title: 可编辑标签页
description: 可关闭、可新增、可滚动的标签条，适合编辑器或终端。
---

可编辑标签条像编辑器的标签：每个标签都能关闭，加号新增一个，标签条过长时滚动并保持当前标签可见。标签列表、活动索引与标题都是页面状态。

## 关闭与新增

```go
strip := m.strip.View("会话", &m.active, editabletabs.Spec{
    Tabs: m.tabs, Addable: true,
    CloseLabel: "关闭", AddLabel: "新增标签",
})
if i, ok := m.strip.Closed(); ok {
    m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
}
if m.strip.Added() {
    m.tabs = append(m.tabs, editabletabs.Tab{Title: m.nextTitle()})
}
```

## 溢出

标签条比标签窄时用滚轮滚动，并把当前标签拉回可见区域；页面仍持有同一份标签列表。

```go
strip.Width(320)
```

## 固定标签

没有关闭动作的标签是固定的：页面不会移除它，标签条也不为它绘制关闭按钮。
