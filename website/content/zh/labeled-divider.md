---
title: 带文字分隔线
description: 中间带一个词的分隔线，用于登录备选与分节。
---

带文字分隔线分开两块内容并说明它们的关系：两种登录方式之间的「或」，或者组与组之间的小标题。文字可以居中，也可以靠左。

## 居中文字

`divider.Spec{}` 把文字放在两条线中间——常见的登录备选样式。

```go
divider.View("或", divider.Spec{})
```

## 靠左对齐

`Align: divider.Start` 把文字放在开头，适合用来引出新的一节，而不是并列两个等价选项。

```go
divider.View("高级", divider.Spec{Align: divider.Start})
```
