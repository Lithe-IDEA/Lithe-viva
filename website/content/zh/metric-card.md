---
title: 指标卡
description: 由标题、数值和趋势组成的仪表盘指标卡。
---

指标卡说明一个关键数字以及它的走向。数值本身就是重点时用它；读者需要比较很多数字时，应该用表格或图表。

## 单项指标

卡片包含当前值、趋势、比较周期和用于识别的图标。

```go
metriccard.View("活跃会话", metriccard.New().
    Title("活跃会话").Value("12,840").
    Trend("较上周 +18.2%").Up().
    Description("与前 7 天相比").
    Icon(icon)).
    FillWidth().Height(150)
```

## 趋势对比

`Up` 把趋势画成改善，`Down` 画成变差。窗口够宽时把两张卡并排，不够宽时上下叠放。

```go
ui.Row().FillWidth().Gap(16).Children(func() {
    metriccard.View("收入", metriccard.New().
        Title("收入").Value("$48.2K").Trend("+12.4%").Up()).
        Grow(1).Height(120)
    metriccard.View("退款", metriccard.New().
        Title("退款").Value("$1.3K").Trend("+4.1%").Down()).
        Grow(1).Height(120)
})
```
