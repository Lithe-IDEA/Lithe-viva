---
title: 消息
description: 带头像、元数据与可组合正文槽的消息行。
---

消息组合对话中的一行：头像、名字、时间、正文与操作。每一部分都由页面提供，所以同一行既能装气泡，也能装引用或富内容，不必再造一个组件。

## 收到的消息

```go
message.View("消息", message.New().
    Name("Ari · 设计").Time("09:42").Avatar("AR").
    Body("原生预览已就绪。").
    Actions(m.actions)).FillWidth()
```

## 双向消息

`End()` 镜像整行：头像移到末尾，气泡与元数据靠右。每个方向用一行，而不是每个方向一个组件。

```go
message.View("发送的消息", message.New().End().
    Name("我").Time("已送达").Avatar("YO").
    Surface(ui.BubblePrimary).
    Body("发布紧凑变体。")).FillWidth()
```

## 连续消息

`message.Group` 为重复行预留头像列，只在最后一行显示头像与时间，一个人连发的几条因此读作一块。
