---
title: 代码编辑器
description: 等宽网格代码视图，带行号、括号配对与查找标记。
---

代码编辑器在字符网格上绘制源码：每个单元格一列，CJK 占两格，行号、当前行与括号配对都按这个网格计算。文本与撤销留在调用方的 `text.Editor`；视图只负责绘制。

## 编辑

```go
editor := text.NewEditor(source)
view.Paint(canvas, theme, bounds, components.CodeEditorSnapshot{
    ID: id, Value: editor.String(), Language: "go",
    LineNumbers: true, CurrentLine: true, MatchBrackets: true,
    TabWidth: 4,
})
```

## 软换行

`Wrap` 在单词处折行长行，行号只标在每行的第一行；不换行时视图横向滚动并跟随插入点。

```go
snapshot.Wrap = true
```

## 查找与替换

`PaintFindBar` 只画条并声明命中——查询、选项、计数、上一个/下一个、替换——由页面用 `text/find.Session` 驱动。

```go
state.paintCodeEditorFindBar(canvas, theme, bounds, sample)
```

## 标记与选区

`Marks` 在文本后面画查找匹配并突出当前项；跨行选区在每行末尾多画半格，让换行看起来也被选中。
