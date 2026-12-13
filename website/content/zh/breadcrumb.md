---
title: 面包屑
description: 带链接、折叠中间层级和当前位置的层级导航。
---

面包屑说明读者在哪里、如何回到上层。链接是页面自己的动作；最后一项是当前位置，不是链接。

## 完整路径

放得下时，每一层都可见。

```go
m.path.View("位置", breadcrumb.Spec{
    Items: m.places, MoreLabel: "更多",
})
```

## 折叠路径

`Max` 保留指定数量的条目，把中间层级收进「更多」菜单；首尾仍然可见，层级依然读得懂。

```go
m.path.View("位置", breadcrumb.Spec{
    Items: m.places, MoreLabel: "更多", Max: 3,
})
```

## 选择

`Clicked` 报告哪一层请求导航；怎么解释、如何更新当前位置由页面决定。

```go
if index, ok := m.path.Clicked(); ok {
    m.open(index)
}
```
