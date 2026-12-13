---
title: 字段
description: 结构化字段：标签、说明、错误与调用方控件的插槽。
---

字段把一个表单控件和读者需要的一切包在一起：标签、说明、必填标记与错误。控件本身是页面声明的子节点，所以同一个字段今天装文本输入，明天装选择器。

## 垂直

`ui.FormField` 返回插槽，页面用自己的控件填进去。

```go
ui.FormField(form, "工作邮箱").Children(func() {
    ui.TextField(email, "工作邮箱", "", ui.WithID(fieldInput))
})
```

## 响应式方向

`FieldResponsive` 在窄栏里把标签放在控件上方，空间足够时移到控件旁边。

```go
form.Orientation = ui.FieldResponsive
```

## 错误

在同一个字段状态上设置 `Invalid`、`Required` 与 `Error`；元数据与控件自身的语义保持一致。

```go
form.Invalid = field.Invalid
form.Required = true
form.Error = "请输入有效的工作邮箱。"
```
