---
title: Time Picker
description: A time field with scrolling hour and minute columns, and optional seconds.
---

A time picker opens columns of hours and minutes; clicking a number selects it and the arrows move within the current column, with left/right switching columns. The time is the page's value and applies as soon as it is chosen.

## Choosing a time

```go
m.start = timepicker.New().Placeholder("Pick a time").MinuteStep(5)
m.start.View("Start", &m.time).Width(200)
```

## Seconds

`Seconds()` adds the third column; `SecondStep` limits which seconds are offered.

```go
m.exact = timepicker.New().Seconds().MinuteStep(5)
```

## Steps

Minute and second steps keep the list short: a five-minute step is a scheduling UI, a one-minute step is a log filter.
