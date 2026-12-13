---
title: 评分
description: 星级评分：点击选择，支持半星与只读展示。
---

评分控件收集一个分数。点击星星设置数值，再点当前星清零，方向键微调。数值归页面所有；控件只报告变化。

## 星级评分

`rate.New()` 配页面持有的数值。悬停会预览分数，读者在落定之前就能看到结果。

```go
m.rate = rate.New()
m.rate.View("评分", &m.score)
```

## 半星

`AllowHalf` 接受半星步进；指针位置决定落在 n 还是 n+0.5。

```go
m.rate = rate.New().AllowHalf().Size(28)
m.rate.View("半星评分", &m.score)
```

## 只读

`ReadOnly` 只展示分数、不接受输入；`Count` 设定刻度共有几颗星。

```go
m.rate = rate.New().ReadOnly().Count(10).Size(16)
m.rate.View("平均分", &m.average)
```
