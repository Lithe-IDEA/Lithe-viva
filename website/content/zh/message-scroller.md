---
title: 消息滚动区
description: 外部控制偏移的消息视口，带滚动条与跳转按钮。
---

消息滚动区展示比视口更高的会话，偏移由页面持有。滚轮、滚动条与更早/更晚按钮都报告新偏移；控件从不自己滚动。

## 消息流

```go
stream.Offset = m.offset
stream.EarlierID, stream.LaterID = earlierID, laterID
stream.ScrollbarID = barID
messagescroller.View("消息流", &stream).FillWidth().Height(278)
```

## 接近末尾

同一个视口从接近末尾的偏移开始：两个按钮都可用，每次点击把调用方偏移移动一页。

```go
m.offset = 72
```

## 页面持有什么

偏移、标签与消息行都是页面状态。滚到底部是页面设置偏移的结果，而不是新消息到达时控件自己播放的动画。
