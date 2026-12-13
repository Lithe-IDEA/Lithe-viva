---
title: Chart Downsample
description: Reduce a hundred thousand points to the pixel budget before drawing.
---

A history chart often has far more samples than the plot has pixels. Downsampling keeps the shape of the series while cutting the work per frame: the marks that matter are the extremes inside every bucket, not every sample.

## Largest-triangle reduction

`Downsample` returns the indices to keep. The bucket edges and every bucket's most prominent point survive, so spikes are not smoothed away by a plain average.

```go
samples := make([]float32, 100_000)
// fill the history
keep := chart.Downsample(nil, nil, samples, 400)
x := make([]float32, len(keep))
reduced := make([]float32, len(keep))
for i, index := range keep {
    x[i] = float32(index)
    reduced[i] = samples[index]
}
m.cpu.Chart = chart.AreaChart{
    Series: []chart.Series{{Key: "cpu", Label: "CPU samples", Color: palette.Chart[2]}},
    X: x, Values: [][]float32{reduced},
    Fill: chart.FillSolid, Curve: chart.CurveLinear, StrokeWidth: 1.5,
    XAxis: chart.Axis{Linear: true, Ticks: 6}, Grid: chart.GridHorizontal,
    Label: "CPU samples", Version: 1,
}
```

## When to reduce

Reduce once when the data changes, not on every paint. The plot then receives a series sized to its width and stays cheap while the tooltip still reports the real point.
