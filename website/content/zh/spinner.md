---
title: 旋转指示器
description: 由调用方推进相位的轻量加载指示器。
---

旋转指示器说明工作正在进行，但不声称还要多久。组件只画一帧；推进相位和安排下一帧都由调用方负责，空闲窗口因此不会自己动起来。

## 加载行

指示器放在说明正在做什么的文字旁边。相位是 0 到 7 的帧号。

```go
components.PaintSpinner(canvas, theme, bounds, components.SpinnerPhase(2))
ui.Text("正在同步工作区…")
```

## 相位

八帧并排展示：每一帧都是离散状态，不是动画。步进由调用方决定，开启减少动态效果时可以冻结相位。

```go
for index := range 8 {
    components.PaintSpinner(canvas, theme, bounds[index], components.SpinnerPhase(index))
}
```

## 尺寸

图标最大 16px，在更大的边界内居中，所以同一个指示器既能放进 16px 的行内位置，也能放在 48px 的对话框里。

```go
ui.Column().Size(48, 48).Center().Border(1, theme.Border).Radius(5).Children(func() {
    ui.Spinner()
})
```
