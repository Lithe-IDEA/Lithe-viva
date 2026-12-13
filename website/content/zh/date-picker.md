---
title: 日期选择
description: 按钮显示日期、点开月历选取，支持范围限制与键盘。
---

日期选择在按钮上显示已选日期，点击后在下方打开月历。月历打开在已选日期（没有时是今天），方向键按天移动，PageUp/PageDown 换月，回车选择。日期由页面持有。

## 选择日期

```go
m.due = datepicker.New().Placeholder("Pick a date")
m.due.View("截止日期", &m.date).Width(220)
```

## 限制范围

`Min` 与 `Max` 把范围外的日期变暗并拒绝选择；`FirstWeekday` 设置每周起始日。

```go
m.start = datepicker.New().Min(m.today).Max(m.nextMonth)
```

## 键盘

月历把焦点留在一个日期上；方向键只移动不选择，回车才选择。误操作因此可以撤回。
