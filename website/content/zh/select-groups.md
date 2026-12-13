---
title: 分组选择器
description: 选项按带标题的分组展示的选择器。
---

分组选择器只有一个扁平的值列表，却按带标题的段落展示：先是最近的主机，再是全部主机。分组是同一个切片上的区间，值和索引模型都不变。

## 分组

`ui.SelectGroups` 接收标签以及每组起始的索引。

```go
// m.groups 是模型里的 []ui.SelectGroup：
// {Label: "最近", From: 0}, {Label: "全部主机", From: 2}
ui.Select(&m.host, m.hosts, nil, ui.SelectGroups(m.groups))
```

## 顺序

分组必须按递增索引开始并覆盖整个列表；缺口或重叠会让可见段落与模型不一致。
