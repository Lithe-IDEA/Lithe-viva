---
title: 折叠面板
description: 单个可展开、收起的面板。
---

折叠面板把一块内容藏在标题后面，适合大多数读者第一眼不需要的输出或细节；几块内容属于同一组时应该用折叠组，避免展开一个把其他项推得不可预期。

## 可展开

`CollapsibleState.Open` 是页面持有的状态：标题切换它，内容由页面声明。

```go
m.panel.Open = m.open
ui.Collapsible(&m.panel, "3 个构建产物", func() {
    ui.Text("viva-darwin-arm64      3.8 MiB").Mono().Muted()
    ui.Text("viva-windows-amd64     4.1 MiB").Mono().Muted()
})
```

## 禁用

禁用的面板保留可读标题，但永远不会展开；内容确实不可用时才用它，而不只是「收起」。

```go
m.panel.Disabled = true
ui.Collapsible(&m.panel, "禁用的构建产物", func() { /* 永不显示 */ })
```
