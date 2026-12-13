---
title: 头像裁切
description: 圆形或自定义比例的裁切表面，支持拖动、缩放与源矩形。
---

头像裁切把位图放到裁切表面上：拖动调整位置，滚轮、滑杆与按钮缩放，编辑器报告选中的源矩形，页面据此保存裁切结果。

## 圆形裁切

```go
editor.Bitmap = m.bitmap
editor.State = m.crop
editor.AspectRatio, editor.Circular = 1, true
editor.MaxStageSize = 320
editor.View("头像裁切").FillWidth().MaxWidth(440)
sourceRegion := editor.Layout().Crop
m.crop = editor.State
```

## 自定义宽高比

同一个 API 换成 `16/9` 与 `Circular = false` 即可裁封面图；源矩形仍由调用方保存。

```go
editor.AspectRatio, editor.Circular = 16.0/9.0, false
```

## 页面持有什么

位图、裁切状态与文案都是页面值；编辑器负责手势与几何，保存裁切就是保存 `Layout().Crop`。
