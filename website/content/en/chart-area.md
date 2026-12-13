---
title: Area Chart
description: Areas and lines from typed slices, with axes, grid, stacking and hover.
---

An area chart shows a value over time. The component owns the axes, the grid, the legend and the hover index; the caller passes typed slices and picks a curve, a fill and a stacking mode.

## Gradient area

One series with a smooth curve, filled from its colour towards transparent. The gradient endpoints are caller data, so a series can fade to its own alpha instead of the theme's default.

```go
transparent := palette.Chart[0]
transparent.Alpha = 0
m.visitors.Chart = chart.AreaChart{
    Series: []chart.Series{{Key: "native", Label: "Native", Color: palette.Chart[0],
        AreaStyle: &chart.AreaStyle{Opacity: .24, Gradient: &chart.AreaGradient{From: palette.Chart[0], To: transparent}}}},
    X: m.weeks, Values: [][]float32{m.native},
    Curve: chart.CurveMonotone, Legend: chart.LegendBottom, Version: 1,
}
chart.View("Monthly visitors", &m.visitors).Height(280)
```

## Line and dots

`FillNone` draws just the line, and `Dots` marks each point; the grid on both axes helps when the reader reads exact values.

```go
area.Fill, area.Dots = chart.FillNone, true
area.Grid, area.Legend = chart.GridBoth, chart.LegendBottom
```

## Step and stacked

`CurveStep` holds each value until the midpoint; `Stack` sums the series from the bottom up and scales the axis to the total.

```go
area.Curve, area.Fill = chart.CurveStep, chart.FillSolid
area.Stack = chart.StackStacked
```

## Percent stacked

`StackExpand` normalises every x to 100%, so the chart compares shares instead of totals.

```go
area.Stack, area.Curve = chart.StackExpand, chart.CurveMonotone
```

## Hover and keyboard

The plot reports the hovered index under the pointer or the arrow keys; the tooltip flips at the edges so it stays inside the card.

```go
area.Version = 1
chart.View("Monthly visitors", &m.visitors).Height(280)
```
