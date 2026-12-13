---
title: 轮播
description: 裁剪视口，索引与偏移都由应用持有。
---

轮播通过一个裁剪视口一次展示一张幻灯片。上一张/下一张只改变调用方持有的索引；滑动之间的偏移是页面自己驱动的动画。

## 水平

`ItemCount`、`Index` 和幻灯片绘制函数组成模型。按钮位于视口外侧，所以视图要和页面边缘、标题留出边距。

```go
demo.view.ItemCount = 3
demo.view.Index = int(m.index)
demo.view.Orientation = carousel.Horizontal
demo.view.PreviousID, demo.view.NextID = previous, next
carousel.View("轮播", &demo.view).FillWidth().Height(200).MarginX(32)
```

## 垂直

`Orientation` 切换内容轴；几何、ID 和偏移模型不变，窄面板因此可以纵向翻页。

```go
demo.view.Orientation = carousel.Vertical
carousel.View("轮播", &demo.view).FillWidth().Height(180).MarginY(44).MarginX(32)
```

## 偏移

`Offset` 是视口在两张幻灯片之间移动的距离。页面在动画帧里推进它，所以轮播自己从不启动计时器。

```go
demo.view.Offset = m.offset
demo.view.Extent = m.extent
```
