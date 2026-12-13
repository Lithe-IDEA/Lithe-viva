---
title: 多选
description: 可搜索、可创建、逐个移除的多选选择器。
---

多选保存多个值并允许读者修改：输入即过滤，回车创建新条目，每个已选标签都有自己的移除控件。值列表由页面持有。

## 多选与创建

`AllowCreate` 把查询变成新选项；`Open` 让静态页面初始展开。

```go
tags := &multiselect.State{AllowCreate: true, MatchCaseInsensitive: true, Open: true}
picker := multiselect.New(tags)
picker.View(multiselect.Spec{
    Label: "标签", Placeholder: "选择或创建标签",
    Options: m.options, Removes: m.removes,
}).FillWidth()
```

## 禁用

禁用的选择器保留标签可见，并拒绝编辑、展开与移除。

```go
picker.Disabled(true)
```
