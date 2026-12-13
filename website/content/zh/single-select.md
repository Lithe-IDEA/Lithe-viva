---
title: 单选选择器
description: 由调用方持有选中值的页面选择器，可创建新条目，也可禁用。
---

单选选择器从列表里选一个值，或创建一个新值。值是页面的字符串；控件选择后收起、支持清空，表单只读时整体惰性。

## 单选与创建

`AllowCreate` 允许读者输入新名称并回车创建；`Placeholder` 同时充当这段输入的提示。

```go
selection := components.SingleSelectState{AllowCreate: true}
ui.Select(&m.group, groups, nil).
    Label("分组").Placeholder("选择或创建分组").FillWidth()
```

## 禁用

`Disabled(true)` 保留当前值可见，同时拒绝输入与选择。

```go
ui.Select(&m.locked, groups, nil).Label("分组").Disabled(true).FillWidth()
```
