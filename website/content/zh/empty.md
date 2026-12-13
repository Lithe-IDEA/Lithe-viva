---
title: 空状态
description: 居中图标、标题与说明，用于没有数据的表面。
---

空状态说明列表或页面为什么没有内容，以及下一步可以做什么。操作区是页面在说明下方声明的内容，所以空状态本身就能给出第一步。

## 默认

图标在标题上方，说明这里将会出现什么，页面自己的按钮放在下面。

```go
empty.View(empty.Spec{
    Icon: folderIcon,
    Title: "还没有项目",
    Description: "创建一个项目即可开始。",
}, m.actions).FillWidth()
```

## 图标容器

`Boxed` 把图标放进弱化的圆角方块，需要比裸图标更有存在感时使用。

```go
empty.View(empty.Spec{
    Icon: folderIcon, Boxed: true,
    Title: "还没有项目",
    Description: "创建一个项目即可开始。",
}, m.actions).FillWidth()
```
