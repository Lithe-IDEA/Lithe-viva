---
title: Bar Chart
description: Grouped and stacked bars that share the area chart's axes, states and hover model.
---

A bar chart compares values across categories. Series can stand side by side or stack into one bar; the axes, the hover index and the keyboard model are the same ones the area chart uses.

## Grouped bars

Each category gets one bar per series, side by side. The top of every bar gets the rounded cap, so a single bar reads as one shape.

```go
bars := chart.BarChart{
    Series: m.series, Values: m.values,
    XAxis: chart.Axis{Format: m.month}, Grid: chart.GridHorizontal,
    Legend: chart.LegendBottom,
    Label: "Monthly visitors", Version: 1,
}
chart.Bar("Monthly visitors", &bars).Height(280)
```

## Stacked bars

`Stack` sums the series within a category; only the top cap is rounded, so the stack reads as one column.

```go
bars.Stack = chart.StackStacked
chart.Bar("Monthly visitors", &bars).Height(280)
```

## Hover and keyboard

The plot reports the hovered index, so a tooltip or a highlight reads the same way for bars and areas. Arrow keys move the index; the chart keeps the selection until the pointer leaves or focus moves away.

```go
m.bars.Tooltip = &m.tip
m.bars.Highlight = m.index
```
