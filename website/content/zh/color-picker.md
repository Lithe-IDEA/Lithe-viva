---
title: 颜色选择器
description: 应用持有的 HSV 草稿，支持拖动、方向键、HEX 输入与确认取消。
---

颜色选择器编辑草稿颜色：色相条、饱和度/亮度区、HEX 输入，以及可选的透明度条。读者确认前不会应用任何东西，取消即恢复已保存的颜色。

## 选择颜色

```go
ui.ColorPicker(&m.picker, &m.color, "自定义颜色")
```

## 透明度

`ShowAlpha` 增加透明度条并接受 `#RRGGBBAA`；棋盘格直接展示透明部分，而不是猜一个背景色。

```go
ui.ColorPicker(&m.picker, &m.color, "自定义颜色").ShowAlpha(true)
```

## 确认与取消

`Applied` 报告确认；草稿在此之前一直是页面值，半选的颜色不会意外进入文档。
