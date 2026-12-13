---
title: 停靠布局
description: 侧栏、主区域与底部条带组成的停靠框架。
---

停靠布局安排应用外壳：左侧导航、中间工作区、下方或旁边的条带。布局就是页面组合的普通行列；组件提供框架与间距，不规定固定的面板集合。

## 布局

```go
ui.Column().Height(200).Gap(8).Children(func() {
    ui.Row().Grow(1).Gap(8).Children(func() {
        ui.Column().Width(64).Background(ui.PageTheme().Muted).Children(func() {
            ui.Text("导航")
        })
        ui.Column().Grow(1).Basis(0).Gap(8).Children(func() {
            ui.Row().Grow(1).Gap(8).Children(func() {
                ui.Column().Grow(1).Basis(0).Background(ui.PageTheme().Card)
                ui.Column().Width(180).Background(ui.PageTheme().Muted)
            })
        })
    })
})
```

## 调整面板

给面板显式宽度，或用 `Basis(0)` 均分。需要读者拖动分隔线的停靠布局应复用列宽调整原语，而不是自己写命中测试。
