---
title: 详情列表
description: 带标签的键值列表，可按列排布、带边框、纵向或紧凑。
---

详情列表展示某个对象的属性：一台主机、一个账号、一次构建。标签在前、值在后；布局决定一行放几对。

## 详情

`LabelWidth` 把标签对齐成一列，`Columns` 指定一行放几对。需要更多空间的条目可以跨列。

```go
descriptions.View("主机详情", descriptions.Spec{
    Title: "主机详情", Items: m.details, LabelWidth: 72,
}).FillWidth()
```

## 带边框

`Bordered` 画出表格样式、标签单元着色。详情是作为一条记录来读、而不是当作散文时用它。

```go
descriptions.View("主机详情", descriptions.Spec{
    Items: m.details, Columns: 2, Bordered: true, LabelWidth: 96,
}).FillWidth()
```

## 纵向与紧凑

`Vertical` 把标签放在值上方，`Small` 收紧行高。两列表格在窄侧边栏里会换行时，纵向形态更合适。

```go
descriptions.View("主机详情", descriptions.Spec{
    Items: m.details, Vertical: true, Size: descriptions.Small,
}).FillWidth()
```
