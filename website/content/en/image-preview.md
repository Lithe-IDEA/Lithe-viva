---
title: Image Preview
description: A thumbnail that opens a dialog to zoom, fit, show actual size and pan.
---

An image preview keeps the picture small until the reader asks for it. The thumbnail is the page's own control; opening the preview is one call, and the dialog owns zoom, fit, pan and closing.

## Thumbnail and preview

The demo opens the preview from a pressed thumbnail. Wheel and `+`/`-` zoom, `0` fits the image back to the window, dragging pans, and Escape closes.

```go
if m.thumbnail.Clicked() {
    m.preview.Open()
}
m.preview.View(imagepreview.Spec{Bitmap: m.bitmap, Title: "Screenshot"})
```

## Zoom and pan

The dialog keeps its own zoom and offset while it is open; the page keeps the bitmap. Fit is the starting state, so a large screenshot opens readable instead of cropped.

```go
m.preview.View(imagepreview.Spec{Bitmap: m.bitmap, Title: "Screenshot"})
```
