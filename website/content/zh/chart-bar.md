---
title: 柱状图
description: 分组与堆叠柱状图，与面积图共用坐标轴、状态和悬停模型。
---

柱状图按类别比较数值。序列可以并排，也可以叠成一根柱；坐标轴、悬停索引和键盘模型都与面积图一致。

## 分组柱状图

每个类别里每个序列各占一根柱、并排排列。每根柱的顶端都做圆角，单根柱看起来是一个完整形状。

```go
bars := chart.BarChart{
    Series: m.series, Values: m.values,
    XAxis: chart.Axis{Format: m.month}, Grid: chart.GridHorizontal,
    Legend: chart.LegendBottom,
    Label: "月访问量", Version: 1,
}
chart.Bar("月访问量", &bars).Height(280)
```

## 堆叠柱状图

`Stack` 把同一类别里的序列相加；只有最上端做圆角，整叠看起来是一根柱。

```go
bars.Stack = chart.StackStacked
chart.Bar("月访问量", &bars).Height(280)
```

## 悬停与键盘

绘图区报告悬停索引，所以提示框和高亮在柱状图与面积图上表现一致。方向键移动索引；指针离开或焦点移走之前，图表保留当前选择。

```go
m.bars.Tooltip = &m.tip
m.bars.Highlight = m.index
```
