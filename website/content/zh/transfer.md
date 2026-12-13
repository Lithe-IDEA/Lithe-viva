---
title: 穿梭框
description: 在两栏之间移动条目的选择控件。
---

穿梭框通过移动条目来编辑选择：要启用的主机、要授予的权限。完整条目切片与目标列表都由页面持有；控件只报告发生了移动。

## 移动条目

```go
m.moves = transfer.New()
m.moves.View("主机", transfer.Spec{
    Items:  m.hosts,
    Titles: [2]string{"可用", "已选择"},
}).FillWidth()
if m.moves.Changed() {
    // 条目已移动
}
```

## 哪边属于哪里

把归属放在模型里而不是控件里：条目的目标标记决定它显示在哪一栏，同一份数据同时驱动穿梭框和页面其他部分。
