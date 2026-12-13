---
title: Image View
description: A decoded bitmap fitted to its viewport, shown at actual pixels, or zoomed and panned.
---

An image view places a bitmap the application already decoded. It owns the fit and the pixel mapping, not the decode: the page supplies bounded pixels, and the view keeps one image pixel one device pixel at any display scale.

## Fit

`Fit()` centres the whole image inside the viewport and scales it down when needed; the page gives the viewport size.

```go
m.view.Reset().Bitmap(m.bitmap).Fit()
image.View("Fit preview", &m.view).FillWidth().Height(240)
```

## Actual pixels

`Actual()` maps one bitmap pixel to one device pixel, which is what a 1:1 inspection needs on a fractional DPI screen.

```go
m.view.Reset().Bitmap(m.bitmap).Actual()
image.View("Actual pixels", &m.view).Size(160, 100)
```

## Zoom and pan

`Zoom` and `Pan` are caller state; the view clips the larger image to its viewport and leaves the pointer and wheel to the page.

```go
m.view.Reset().Bitmap(m.bitmap).Zoom(m.zoom).Pan(m.pan)
image.View("Zoom and pan", &m.view).FillWidth().Height(240)
```
