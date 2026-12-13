---
title: 多行文本
description: 多行文本区域，编辑状态由调用方持有。
---

多行文本用平台自己的文本服务编辑多行内容：软换行、光标、选择与输入法组合都来自文本系统，值与字段状态由页面持有。

## 项目说明

```go
ui.TextArea(&m.notes, "项目说明", "").Height(142)
```

## 随内容增高

`AutoGrow` 按自身行数决定高度，最多五行；超过后文本在框内滚动，插入点保持可见。

```go
ui.TextArea(&m.notes, "项目说明", "").AutoGrow(5)
```

## 选择与输入法

快照形式可以同时展示选择区、插入点与输入法组合——可编辑字段做不到，因为编辑器的选择永远位于组合之内。

```go
components.PaintTextarea(canvas, theme, field.Rect(), components.TextareaSnapshot{
    ID: id, Value: value, DisplayValue: value, ReadOnly: true,
    Focused: true, ShowCaret: true, Caret: caret,
    SelectionStart: 0, SelectionEnd: 6,
    CompositionStart: caret + 1, CompositionEnd: len(value),
})
```

## 状态

同一个 `ui.Field` 承载错误、只读与禁用的外观；让字段只读的是缺失的编辑器，而不是另一个控件。
