---
title: Statistic
description: A label and a large number, with precision, grouping, affixes and status colours.
---

A statistic puts one number in front of the reader: a title, the value, and how to read it. It is for dashboards and summaries, not for editable quantities.

## Values

`Precision` fixes the decimal places, `Group` adds thousands separators and `Suffix` carries the unit. The number is the same data the rest of the page uses.

```go
m.sessions = statistic.New()
m.sessions.View(statistic.Spec{Title: "Active sessions", Value: m.count, Group: true})
m.latency.View(statistic.Spec{Title: "Latency", Value: m.ms, Precision: 1, Suffix: " ms"})
```

## Status colours

`Status` colours the value by meaning: a latency inside the budget is a success, an error rate is a danger.

```go
demo.latency.View(statistic.Spec{Title: "Latency", Value: 23.46, Precision: 1, Suffix: " ms", Status: ui.StatusSuccess})
demo.errors.View(statistic.Spec{Title: "Error rate", Value: 4.2, Precision: 1, Suffix: "%", Status: ui.StatusDanger})
```

## Missing data

A NaN or an infinity is not a number to print: the statistic shows a dash, so the layout stays and the reader sees that the value is missing instead of `NaN`.

```go
demo.missing.View(statistic.Spec{Title: "No data", Value: math.NaN()})
```
