---
title: Metric Card
description: A dashboard card with a title, a value and a trend.
---

A metric card states one key number and how it is moving. Use it where the value is the story; when the reader needs to compare many numbers, use a table or a chart instead.

## Single metric

The card carries the current value, the trend, the period it is compared with and an icon for recognition.

```go
metriccard.View("Active sessions", metriccard.New().
    Title("Active sessions").Value("12,840").
    Trend("+18.2% from last week").Up().
    Description("Compared with the previous 7 days").
    Icon(icon)).
    FillWidth().Height(150)
```

## Trends

`Up` paints the trend as an improvement and `Down` as a regression. Put the cards in a row when the window has space for both, and stack them when it does not.

```go
ui.Row().FillWidth().Gap(16).Children(func() {
    metriccard.View("Revenue", metriccard.New().
        Title("Revenue").Value("$48.2K").Trend("+12.4%").Up()).
        Grow(1).Height(120)
    metriccard.View("Refunds", metriccard.New().
        Title("Refunds").Value("$1.3K").Trend("+4.1%").Down()).
        Grow(1).Height(120)
})
```
