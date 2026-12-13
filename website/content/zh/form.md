---
title: 表单
description: 无注册表的字段布局与显式控件语义。
---

表单布置字段并直接说明语义：没有 schema、没有注册、没有隐藏的状态对象。每个字段的标签、说明、消息与错误都由页面给出，控件也是页面的子节点。

## 账户字段

```go
ui.FormField(form, "用户名").Children(func() {
    ui.TextField(field, "用户名", "", ui.WithID(formInput))
})
```

## 帮助消息

`Message` 在字段下显示中性提示——可用性、提示、非错误的服务端回应。

```go
form.Message = "用户名可用。"
```

## 校验

`Error` 取代消息，同时把控件标为无效；读者在被拒绝的控件旁边看到原因。

```go
form.Invalid = field.Invalid
form.Error = "至少使用三个字符。"
```
