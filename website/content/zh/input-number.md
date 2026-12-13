---
title: 数字输入
description: 带两侧步进按钮和方向键的数字输入，支持范围与小数位。
---

数字输入维护一个带范围的数字：两侧按钮步进，方向键步进，PageUp/PageDown 一次十步。数值归页面所有；控件负责夹取与格式化。

## 带范围

`Min` 与 `Max` 限定数值。输入后回车或失焦生效，超出范围会被夹回。

```go
m.port = inputnumber.New().Min(1).Max(65535)
m.port.View("端口", &m.portValue).Width(200)
```

## 小数与只读

`Step(0.1)` 同时设定步长和小数位。`ReadOnly` 只展示数字，不接受编辑。

```go
m.opacity = inputnumber.New().Step(0.1).Min(0).Max(1)
m.total = inputnumber.New().ReadOnly()
m.opacity.View("不透明度", &m.opacityValue).Width(200)
m.total.View("总数", &m.totalValue).Width(200)
```
