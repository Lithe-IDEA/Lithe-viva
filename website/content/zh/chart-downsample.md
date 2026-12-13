---
title: 图表降采样
description: 把十万点按像素预算缩减后再绘制历史曲线。
---

历史曲线往往比绘图区像素多得多。降采样在保留曲线形状的同时降低每帧工作量：每个桶里重要的是极值点，而不是每个采样点。

## 最大三角形降采样

`Downsample` 返回需要保留的索引。桶的边界和每个桶里最突出的点都会留下，所以毛刺不会被普通平均抹平。

```go
samples := make([]float32, 100_000)
// 填充历史数据
keep := chart.Downsample(nil, nil, samples, 400)
x := make([]float32, len(keep))
reduced := make([]float32, len(keep))
for i, index := range keep {
    x[i] = float32(index)
    reduced[i] = samples[index]
}
m.cpu.Chart = chart.AreaChart{
    Series: []chart.Series{{Key: "cpu", Label: "CPU 采样", Color: palette.Chart[2]}},
    X: x, Values: [][]float32{reduced},
    Fill: chart.FillSolid, Curve: chart.CurveLinear, StrokeWidth: 1.5,
    XAxis: chart.Axis{Linear: true, Ticks: 6}, Grid: chart.GridHorizontal,
    Label: "CPU 采样", Version: 1,
}
```

## 何时降采样

数据变化时缩减一次，而不是每帧都做。绘图区拿到的序列与宽度匹配，悬停仍然报告真实点位。
