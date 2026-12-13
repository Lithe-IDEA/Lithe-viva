---
title: 输入框
description: 由平台文本服务支撑的单行文本输入。
---

输入框编辑一行文本。桌面端由平台文本服务管理光标、选区和输入法，只有可编辑时才连接 Go 编辑器；没有文本服务的运行器仍然会画值和各种状态。

## 真实编辑

`TextField` 接收页面持有的值、标签和占位文字。id 决定了文本服务要聚焦的命中区域。

```go
// m.name 初始为 "Viva 文本输入"。
ui.TextField(&m.name, "Name", "输入中文或 English…")
```

## 空值提示

值为空时显示占位文字；字段上方的标签在任何输入之前就说明了这里要填什么。

```go
// m.name 为空。
ui.TextField(&m.name, "Name", "输入中文或 English…")
```

## 校验

当前文本不满足表单要求时设置 `Invalid`。提示放在字段旁边，不要塞进占位文字里。

```go
m.email.Invalid = !strings.Contains(m.email.Text(), "@")
ui.TextField(&m.email, "Email", "name@example.com")
```

## 禁用与只读

`Disabled` 让字段变暗并移出可达范围。`ReadOnly` 保留普通外观，允许选择和复制，但不接受修改。

```go
m.disabled.Disabled = true
ui.TextField(&m.disabled, "Disabled", "")
ui.TextField(&m.readOnly, "Read-only", "").ReadOnly(true)
```

## 圆角与字号

圆角和字号属于这次调用，所以一个字段可以是大字的胶囊形，而不影响旁边的字段。

```go
ui.TextField(&m.pill, "Pill", "").FontSize(16).Radius(gfx.RadiusFull)
ui.TextField(&m.square, "Square", "").FontSize(12).Radius(2).ReadOnly(true)
```
