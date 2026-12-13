---
title: 原生选择器
description: 由操作系统拥有弹窗生命周期的选择触发器。
---

原生选择器外观与选择器一致，但把弹窗交给平台：菜单是系统的，页面只看到选中的值和打开快照。

## 系统弹窗

`ui.Select` 绑定调用方的字符串；标签和提示在触发器上，弹窗由平台负责。

```go
ui.Select(&m.environment, []string{"Development", "Staging", "Production"}, nil).
    Label("Environment").Hint("Choose environment").FillWidth()
```

## 状态

同一个触发器在表单里需要的状态：紧凑、未选择时无效、整体禁用。

```go
ui.Select(&m.region, regions, nil).Label("Region").Placeholder("Select a region").Small().FillWidth()
ui.Select(&m.team, teams, nil).Label("Team").Placeholder("No team").Invalid(m.team == "").FillWidth()
ui.Select(&m.plan, plans, nil).Label("Plan").Disabled(true).FillWidth()
```
