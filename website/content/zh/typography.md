---
title: 文字排版
description: 由主题驱动的文档文字角色。
---

文字排版为文档型界面定义文字角色：标题层级、引导与正文、弱化说明。角色决定字号、字重和颜色，页面不必为正文手挑字号。

## 标题层级

H1 到 H4 依次缩小、减轻。每页只用一个 H1，其余层级跟随它，而不是逐段挑字号。

```go
ui.Text("一级标题").FontSize(ui.PageTheme().Metrics.FontSizeL * 1.5).Weight(gfx.WeightBold)
ui.Text("二级标题").FontSize(ui.PageTheme().Metrics.FontSizeL + 6).Weight(gfx.WeightSemibold)
ui.Text("三级标题").FontSize(ui.PageTheme().Metrics.FontSizeL).Weight(gfx.WeightSemibold)
```

## 正文角色

`Paragraph` 会换行，`Text` 不会。引导、正文、大号与小号覆盖页面主体；换行行为也由角色决定。

```go
ui.Paragraph("原生桌面界面的完整文字系统", 0).
    FontSize(ui.PageTheme().Metrics.FontSizeM + 7).Muted()
ui.Paragraph("段落文字使用主题字号与前景色。", 0).
    FontSize(ui.PageTheme().Metrics.FontSizeM + 3)
```

## 强调与弱化

强调提升字重，弱化降低颜色。说明用弱化色而不是更小字号，密集页面才能保持一套字号刻度。

```go
ui.Text("关键结果使用更高字重。").
    FontSize(ui.PageTheme().Metrics.FontSizeM + 5).Weight(gfx.WeightSemibold)
ui.Text("次要说明使用主题的弱化前景色。").
    FontSize(ui.PageTheme().Metrics.FontSizeM).Muted()
```
