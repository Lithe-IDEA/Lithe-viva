---
title: 面积图
description: 由类型化切片绘制的面积图与折线图，含坐标轴、网格、堆叠与悬停。
---

面积图展示一段时间里的数值。组件负责坐标轴、网格、图例和悬停索引；调用方传入类型化切片，并选择曲线、填充与堆叠方式。

## 渐变面积

单序列、平滑曲线，从序列颜色渐隐到透明。渐变的两个端点由调用方决定，所以序列可以淡到自己的透明度，而不是主题默认值。

```go
transparent := palette.Chart[0]
transparent.Alpha = 0
m.visitors.Chart = chart.AreaChart{
    Series: []chart.Series{{Key: "native", Label: "原生", Color: palette.Chart[0],
        AreaStyle: &chart.AreaStyle{Opacity: .24, Gradient: &chart.AreaGradient{From: palette.Chart[0], To: transparent}}}},
    X: m.weeks, Values: [][]float32{m.native},
    Curve: chart.CurveMonotone, Legend: chart.LegendBottom, Version: 1,
}
chart.View("月访问量", &m.visitors).Height(280)
```

## 折线与数据点

`FillNone` 只画线，`Dots` 标出每个点；两个方向都开网格，读者才能读出准确数值。

```go
area.Fill, area.Dots = chart.FillNone, true
area.Grid, area.Legend = chart.GridBoth, chart.LegendBottom
```

## 阶梯与堆叠

`CurveStep` 让每个值保持到相邻两点的中点；`Stack` 自下而上相加序列，纵轴按总量缩放。

```go
area.Curve, area.Fill = chart.CurveStep, chart.FillSolid
area.Stack = chart.StackStacked
```

## 百分比堆叠

`StackExpand` 把每个横坐标归一到 100%，比较的是占比而不是总量。

```go
area.Stack, area.Curve = chart.StackExpand, chart.CurveMonotone
```

## 悬停与键盘

绘图区报告指针或方向键所在的索引；提示框在边缘自动翻转，始终留在卡片内。

```go
area.Version = 1
chart.View("月访问量", &m.visitors).Height(280)
```
