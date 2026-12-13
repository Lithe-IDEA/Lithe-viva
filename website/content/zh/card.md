---
title: 卡片
description: 为调用方布局的内容提供统一表面与间距。
---

卡片给内容一块表面：标题、说明、正文与页脚。里面放什么由页面决定，所以同一个卡片既能装项目摘要，也能装表单或列表。

## 默认

默认尺寸带标题、说明、页面自己的正文，以及带分隔线的页脚。

```go
card.View(card.Spec{
    Title: "原生预览",
    Description: "保留场景节点，只在内容变化时重绘。",
    FooterBorder: true, Footer: m.footer,
}, m.body).FillWidth()
```

## 紧凑

`Size: card.Small` 缩减内边距与间距，适合密集的列；结构不变。

```go
card.View(card.Spec{
    Title: "紧凑预览", Size: card.Small,
    FooterBorder: true, Footer: m.footer,
}, m.body).FillWidth()
```
