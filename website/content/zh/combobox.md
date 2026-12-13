---
title: 组合框
description: 查询、展开与选中状态都由调用方持有的可编辑选择器。
---

组合框把文本域和列表放在一起：输入即过滤选项，点击输入区展开，选中后写回值。查询、展开与选中状态都由页面持有，因此控件不需要注册表。

## 框架

```go
combo := ui.Combobox(&m.target, targets, nil, "框架").Clearable()
combo.Describe(func(index int) ui.ComboboxOption {
    return ui.ComboboxOption{Detail: m.hints[index]}
})
```

## 空结果

没有匹配项时 `Empty` 用一句说明取代列表；查询仍可编辑，读者可以退出这个查询。

```go
combo = combo.Empty("没有匹配的框架").InitiallyOpen(true).InitialQuery("mobile")
```

## 无效

`Invalid` 标出字段，同时保留选项可用——读者可以直接从列表里改正。

```go
combo = combo.Invalid(true).InitiallyOpen(true)
```

## 多选标签

多选形式把已选值显示为可移除标签并自动换行；每个标签有自己的移除命中。

```go
ui.MultiSelect(&m.tags).Options(options).FillWidth()
```
