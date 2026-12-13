---
title: 分段控件
description: 选项顺序稳定的紧凑切换器，单选状态由调用方持有。
---

分段控件在几个视图之间选一个。选项顺序稳定，值是页面持有的字符串，方向键在任何布局下的行为都一致。

## 视图模式

`ui.Choice` 绑定一个字符串和一个稳定的列表；值就是页面持久化的内容。

```go
views := []string{"List", "Board", "Timeline"}
ui.Choice(&m.view, views, nil)
```

## 局部禁用

`DisabledOptions` 把某些索引移出可达范围；方向键会跳过它们，焦点不会落在不可用的视图上。

```go
ui.Choice(&m.view, views, nil).DisabledOptions([]int{2})
```

## 整体禁用

`Disabled(true)` 让整个控件惰性，同时仍显示当前值。

```go
ui.Choice(&m.lockedView, views, nil).Disabled(true)
```
