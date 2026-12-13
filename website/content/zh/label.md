---
title: 字段标签
description: 字段标签、必填标记与禁用状态；点击标签聚焦关联控件。
---

标签给下面的控件命名。关联才是关键：点击标签会聚焦输入框，必填标记属于标签，而不属于占位文字。

## 字段标签

`LabelFor` 把文字与字段的命中区域绑定，标签因此成为到达控件的第二种方式。

```go
ui.Text("工作邮箱").LabelFor(emailID)
ui.TextField(m.email, "工作邮箱", "team@viva.dev", ui.WithID(emailID))
```

## 标签状态

`Required` 追加必填标记；`Disabled` 让标签仍可读，但控件不可用。

```go
ui.Label("显示名称")
ui.Label("组织名称").Required()
ui.Label("禁用字段").Required().Disabled(true)
```
