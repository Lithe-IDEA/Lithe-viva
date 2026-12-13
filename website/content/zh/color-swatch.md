---
title: 颜色块
description: 一排颜色选项，带选中圆环和可禁用选项。
---

颜色块从一个小色板里选一种颜色。选中的块显示圆环，值由页面保存，某个选项可以在保留可见的情况下被禁用。

## 色板

每个色块都是一个命中区域；`TabStop` 让当前选择可被键盘到达，点击另一个会报告新颜色。

```go
colors := [...]ui.Color{{}, ui.RGB(33, 196, 94), ui.RGB(59, 130, 245), ui.RGB(240, 69, 69)}
for index, color := range colors {
    swatch := ui.ColorSwatch(color, m.color == color, labels[index]).TabStop(m.color == color)
    if index == 3 {
        swatch = swatch.Disabled(true)
    }
    if swatch.Clicked() {
        m.color = color
    }
}
```

## 无颜色

空颜色是有效值：第一个色块显示圆环但不填充，读者因此可以回到「使用默认颜色」。
