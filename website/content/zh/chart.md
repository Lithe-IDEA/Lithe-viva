---
title: 图表容器
description: 图表容器、图例与提示框，几何由调用方绘制。
---

图表组件提供框架：绘图区、坐标轴、网格、图例和悬停结构。标记由调用方画，所以柱状图、迷你折线或自定义图形都共用同一个容器和同一套提示框。

## 柱形

`ContainerView` 负责布局并绘制图例；`Draw` 在该布局内运行，每帧拿到解析后的边界。

```go
series := []chart.Series{
    {Key: "native", Label: "原生", Color: palette.Chart[0]},
    {Key: "web", Label: "网页", Color: palette.Chart[1]},
}
m.commits.Series = series
m.commits.Options = chart.ContainerOptions{Legend: chart.LegendBottom}
m.commits.Draw = func(d *ui.DrawContext, layout chart.Layout) {
    plot := layout.PlotBounds
    // 在 plot 内绘制柱形
}
chart.ContainerView("提交次数", &m.commits).Height(244)
```

## 数据提示

提示框也是调用方持有的状态：给出数据行和标题，然后让容器指向它。指针与方向键移动悬停点，提示框在边缘自动翻转。

```go
m.commitsTip = chart.Tooltip{
    Rows: []chart.TooltipRow{{Series: 0, Value: "42"}, {Series: 1, Value: "28"}},
    Options: chart.TooltipOptions{Label: "第 4 周", Indicator: chart.TooltipDot},
}
m.commits.Tooltip = &m.commitsTip
```

## 图例

`LegendBottom` 是默认位置；不需要图例时不传该选项，绘图区会占满整个宽度。

```go
m.commits.Options = chart.ContainerOptions{Legend: chart.LegendBottom}
```
