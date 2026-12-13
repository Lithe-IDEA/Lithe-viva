---
title: 悬停预览
description: 指针停留后延迟打开、可进入内容的预览卡。
---

悬停预览在指针停留后展示某个对象：个人资料、链接目标、定义。与提示不同，它可以被进入——指针移进卡片也不会关闭；与浮层不同，它不需要点击。

## 个人资料预览

```go
ui.HoverCard("@viva-framework", &m.card)
m.card.Title = "Viva Framework"
m.card.Description = "Go 优先、GPU 原生的桌面 UI。"
m.card.Side(hovercard.Bottom).Align(hovercard.Center)
```

## 方向

`Side` 与 `Align` 决定放置；`Right` 适合行首的锚点，`Bottom` 适合工具栏里的触发器。

```go
m.card.Side(hovercard.Right)
```

## 禁用触发器

`Disabled(true)` 保留锚点可见但永不打开预览，适合不可用的账户链接。

```go
m.card.Disabled(true)
```
