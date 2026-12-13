---
title: Avatar Editor
description: A circular or free-ratio crop surface with drag, zoom and a source rectangle.
---

An avatar editor places a bitmap on a crop surface: dragging repositions it, the wheel, the slider and the buttons zoom it, and the editor reports the selected source rectangle so the page can store the crop.

## Circular crop

```go
editor.Bitmap = m.bitmap
editor.State = m.crop
editor.AspectRatio, editor.Circular = 1, true
editor.MaxStageSize = 320
editor.View("Avatar crop").FillWidth().MaxWidth(440)
sourceRegion := editor.Layout().Crop
m.crop = editor.State
```

## Custom aspect ratio

The same API with `16/9` and `Circular = false` crops a cover image; the source rectangle is still the caller's to persist.

```go
editor.AspectRatio, editor.Circular = 16.0/9.0, false
```

## What the page owns

The bitmap, the crop state and the labels are page values; the editor owns the gestures and the geometry, so saving the crop is a matter of storing `Layout().Crop`.
