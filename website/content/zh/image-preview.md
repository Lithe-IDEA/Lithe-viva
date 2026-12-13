---
title: 图片预览
description: 点缩略图打开对话框，可缩放、适应窗口、实际大小与拖动平移。
---

图片预览让图片在读者需要之前保持小尺寸。缩略图是页面自己的控件；打开展示只需一次调用，对话框负责缩放、适应、平移和关闭。

## 缩略图与预览

示例在缩略图按下时打开预览。滚轮与 `+`/`-` 缩放，`0` 回到适应窗口，拖动平移，Esc 关闭。

```go
if m.thumbnail.Clicked() {
    m.preview.Open()
}
m.preview.View(imagepreview.Spec{Bitmap: m.bitmap, Title: "截图"})
```

## 缩放与平移

对话框在打开期间自己保存缩放和偏移，页面只持有位图。初始状态是「适应窗口」，大截图打开时就能读，而不是被裁掉。

```go
m.preview.View(imagepreview.Spec{Bitmap: m.bitmap, Title: "截图"})
```
