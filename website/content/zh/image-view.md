---
title: 图像视图
description: 按视口适配、按实际像素显示，或缩放平移已解码位图。
---

图像视图放置应用已经解码好的位图。它负责适配与像素映射，不负责解码：页面提供有界的像素，视图在任何显示缩放下都保持一个图像像素对应一个设备像素。

## 适配

`Fit()` 把整张图居中放进视口，需要时缩小；视口尺寸由页面给出。

```go
m.view.Reset().Bitmap(m.bitmap).Fit()
image.View("适配预览", &m.view).FillWidth().Height(240)
```

## 实际像素

`Actual()` 把一个位图像素映射到一个设备像素，分数 DPI 下的 1:1 检查就用它。

```go
m.view.Reset().Bitmap(m.bitmap).Actual()
image.View("实际像素", &m.view).Size(160, 100)
```

## 缩放与平移

`Zoom` 与 `Pan` 是调用方状态；视图把更大的图裁剪到视口，指针与滚轮交给页面。

```go
m.view.Reset().Bitmap(m.bitmap).Zoom(m.zoom).Pan(m.pan)
image.View("缩放与平移", &m.view).FillWidth().Height(240)
```
