---
title: 导航菜单
description: 顶层导航，打开状态由调用方持有，链接在浮层中。
---

导航菜单是站点头部的模式：顶层触发器打开一个链接面板。它不是菜单栏——条目是链接而不是命令——浮层面板有自己的内容区，带说明与值。

## 产品

```go
nav.Trigger(products, "产品").Hint("打开产品导航")
nav.Link(docs, "文档").Value("/docs")
nav.ContentLink(guide, "快速开始").
    Description("构建原生窗口与保留式场景。").
    Value("/guide")
```

## 直接内容

`DirectContent` 在没有触发器指示的情况下打开面板，适合头部始终在浮层里展示链接的场景。

```go
nav.DirectContent = true
nav.Open = products
```

## 打开状态

页面持有打开的 ID，并响应被选中的链接；Escape 通过稳定的 dismiss ID 关闭，焦点回到原处。
