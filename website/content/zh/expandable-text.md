---
title: 可展开文本
description: 长文本先折叠，按需展开，并支持复制。
---

可展开文本让段落先保持短小，读者需要时再展开。`Rows` 设定折叠高度；「展开」打开全文，「收起」恢复折叠，不会自行重排页面其余部分。

## 展开与收起

```go
m.about = typography.New()
m.about.View(m.description, typography.Spec{Rows: 3, Expandable: true, Copyable: true}).FillWidth()
```

## 复制

`Copyable` 增加复制按钮，文字进入剪贴板后报告 `Copied`，之后展示什么由页面决定。

```go
if m.about.Copied() {
    m.showToast("已复制")
}
```
