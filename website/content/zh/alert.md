---
title: 提示条
description: 页面内的提示条：状态图标、标题、说明，可带操作与关闭。
---

提示条报告当前页面上发生的事：一次保存、主机密钥变更、离线状态。它待在页面流里而不是浮层里，读者不会丢掉这条消息所指的上下文。

## 说明

最普通的提示条只有标题和说明，用于值得读但不阻塞操作的信息。

```go
alert.View(alert.Spec{
    Title: "同步已完成",
    Description: "所有本地更改都已安全写入磁盘。",
}).FillWidth()
```

## 状态

`StatusSuccess`、`Warning`、`Danger` 的颜色来自主题，同一条提示在浅色和深色下都读得对。

```go
alert.View(alert.Spec{
    Status: ui.StatusDanger,
    Title: "无法删除项目",
    Description: "请先移除仍在使用该项目的发布配置。",
}).FillWidth()
```

## 操作、关闭与横幅

`Action` 加一个按钮，`Closable` 加关闭控件，`Banner` 去掉圆角和侧边框，用于页面顶部。

```go
alert.View(alert.Spec{
    Status: ui.StatusWarning, Title: "主机密钥已变更",
    Action: "核对", Closable: true, CloseLabel: "关闭",
}).FillWidth()
alert.View(alert.Spec{
    Status: ui.StatusDanger, Title: "已离线：更改将稍后同步", Banner: true,
}).FillWidth()
```
