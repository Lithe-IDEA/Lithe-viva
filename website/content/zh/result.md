---
title: 结果页
description: 任务结果页：大状态图标、标题、说明与后续操作。
---

结果页结束一段流程：说明工作是否成功，以及读者接下来能做什么。状态决定图标和颜色；操作区放页面自己的按钮。

## 成功

成功结果用一句话确认结果，细节保持简短——读者本来就知道自己请求了什么。

```go
result.View(result.Spec{
    Status: ui.StatusSuccess,
    Title: "密钥已导入",
    Description: "密钥已保存在你的保险库中。",
}, m.actions).FillWidth()
```

## 失败与警告

同一个页面换成 `StatusDanger` 或 `StatusWarning`，说明失败原因并给出下一步，通常是一次重试。

```go
result.View(result.Spec{
    Status: ui.StatusDanger,
    Title: "导入失败",
    Description: "该文件不是私钥。",
}, m.actions).FillWidth()
```
