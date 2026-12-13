---
title: Markdown
description: 为聊天回答和说明文字解析并排版 Markdown。
---

Markdown 把一段文本变成标题、列表、引用、代码和表格，不必逐块手写。它适合助手回答和说明文字；只有一行内容时用普通文本即可。

## 回答

标题、粗体与行内代码、嵌套列表、引用和链接都按页面文字大小排版。

```go
m.view.Source = answer
m.view.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM}
markdown.View("正在到达的回答", &m.view).FillWidth()
```

## 代码块与表格

围栏代码在单元格内换行，并为复制按钮预留位置；表格列宽根据内容或可用宽度分配。

```go
m.view.Source = blocks
m.view.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM, CodeInset: 28}
markdown.View("代码块与表格", &m.view).FillWidth()
```

## 尚未写完

流式到达的文字可以在写完之前就先排版：未闭合的强调和围栏保持原样，不会把后面的内容吞掉。

```go
m.partialView.Source = partial
m.partialView.Style = markdown.Style{Size: ui.PageTheme().Metrics.FontSizeM}
markdown.View("正在到达的回答", &m.partialView).FillWidth().Height(420)
```
