---
title: Chart
description: A chart container, legend and tooltip around geometry the caller owns.
---

The chart component supplies the frame: plot bounds, axes, grid, legend and the hover anatomy. The caller draws the marks, so a bar chart, a sparkline or something bespoke all use the same container and the same tooltip.

## Bars

`ContainerView` lays out the plot and paints the legend; `Draw` runs inside that layout with the resolved bounds, once per paint.

```go
series := []chart.Series{
    {Key: "native", Label: "Native", Color: palette.Chart[0]},
    {Key: "web", Label: "Web", Color: palette.Chart[1]},
}
m.commits.Series = series
m.commits.Options = chart.ContainerOptions{Legend: chart.LegendBottom}
m.commits.Draw = func(d *ui.DrawContext, layout chart.Layout) {
    plot := layout.PlotBounds
    // paint the bars inside plot
}
chart.ContainerView("Commits", &m.commits).Height(244)
```

## Tooltip

A tooltip is caller-owned state too: give it the rows and the label, then point the container at it. Hover and arrow keys move the point; the tooltip flips at the edges.

```go
m.commitsTip = chart.Tooltip{
    Rows: []chart.TooltipRow{{Series: 0, Value: "42"}, {Series: 1, Value: "28"}},
    Options: chart.TooltipOptions{Label: "Week 4", Indicator: chart.TooltipDot},
}
m.commits.Tooltip = &m.commitsTip
```

## Legend

`LegendBottom` is the default placement; leave the option out when the chart needs no legend and the plot takes the whole width.

```go
m.commits.Options = chart.ContainerOptions{Legend: chart.LegendBottom}
```
