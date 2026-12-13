---
title: 抽屉
description: 从视口边缘进入的模态表面，带显式关闭语义。
---

抽屉把面板从边缘带入：底部用于简短编辑，右侧用于详情。它与对话框一样是模态的——焦点留在内部，遮罩挡住页面——但面板保持边缘形状，而不是居中。

## 底部抽屉

```go
ui.Drawer(&m.open, "工作区设置", ui.DrawerSpec{
    Side: ui.DrawerBottom, Size: 248,
    Description: "立即生效。", Swipe: true,
}, m.body, m.footer)
```

## 侧边抽屉

同一个 API 换成 `DrawerRight` 和宽度；模态契约不随边缘改变。

```go
spec.Side, spec.Size = ui.DrawerRight, 300
```

## 禁用

`Disabled` 保留可见结构、关闭交互，适合只读预览面板。

```go
spec.Disabled = true
```
