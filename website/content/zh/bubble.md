---
title: 对话气泡
description: 两侧聊天气泡，带变体与回应行。
---

对话气泡展示一条聊天消息。对方消息靠行首，读者消息靠行尾；短消息只占自己的宽度，长消息换行，下面可以带一行回应。

## 对话

```go
ui.Bubble("预览已更新，能看到新状态吗？", ui.BubbleSecondary).Self(ui.Start)
ui.Bubble("可以，亮暗主题下都很清晰。", ui.BubbleTinted).Self(ui.End)
```

## 变体

`BubbleSecondary`、`BubbleOutline`、`BubbleDestructive` 区分消息角色：上下文、引用的回答、被阻止的结果。

```go
ui.Bubble("发布被阻止：签名配置缺失。", ui.BubbleDestructive).Self(ui.Start)
```

## 回应

回应是页面自己的文字加命中区域；气泡本身不持有交互状态。
