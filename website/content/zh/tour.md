---
title: 引导
description: 逐步指向页面目标的引导流程。
---

引导在页面里解释一段流程：每一步指向页面已经绘制的控件，界面其余部分保持不动。步骤列表由页面持有，何时启动由页面决定；结束时只报告一次。

## 开始与结束

```go
m.tour = tour.New()
m.tour.Target(0, save)
m.tour.View(tour.Spec{Steps: m.steps})
if m.tour.Finished() {
    m.tourSeen = true
}
```

## 目标

`Target` 把步骤挂到页面声明的控件上：引导借用几何，不移动也不改样式。目标不在屏幕上的步骤应由页面跳过，而不是指向空处。
