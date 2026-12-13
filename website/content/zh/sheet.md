---
title: 侧边面板
description: 从桌面边缘进入、带焦点陷阱的模态面板。
---

侧边面板从边缘滑入并遮住部分视图：设置、详情、一段简短的编辑流程。它把焦点限制在自身内部，只用自身控件关闭，并让下面的工作保持可见，读者知道会回到哪里。

## 右侧面板

```go
ui.Drawer(&m.open, "项目设置", ui.DrawerSpec{
    Side: ui.DrawerRight, Size: 360,
    Description: "保存前更改由调用方持有。",
}, m.body, m.footer)
```

## 底部面板

同一个 API 换成 `DrawerBottom` 与更短的高度，适合只问一个问题的条带。

```go
spec.Side, spec.Size = ui.DrawerBottom, 230
```

## 何时使用

侧边面板用于当前视图旁边的工作。必须阻断一切的决定用警告对话框；锚定在控件上的简短确认用气泡确认。
