---
title: Rate
description: A star rating the reader clicks, with half stars and a read-only form.
---

A rate control collects a score. Clicking a star sets the value, clicking the current star clears it, and the arrow keys adjust it. The value belongs to the page; the control only reports the change.

## Rating

`rate.New()` with a value the page keeps. Hover previews the score, so the reader sees the outcome before committing.

```go
m.rate = rate.New()
m.rate.View("Rating", &m.score)
```

## Half stars

`AllowHalf` accepts half steps; the pointer position decides between n and n+0.5.

```go
m.rate = rate.New().AllowHalf().Size(28)
m.rate.View("Half star rating", &m.score)
```

## Read-only

`ReadOnly` shows a score without accepting input; `Count` sets how many stars the scale has.

```go
m.rate = rate.New().ReadOnly().Count(10).Size(16)
m.rate.View("Average", &m.average)
```
