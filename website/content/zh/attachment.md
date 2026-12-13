---
title: 附件
description: 文件与图片附件，带尺寸、方向和传输状态。
---

附件展示页面已经持有的资源：文件卡片、图片卡片，或一行多个。进度和失败是调用方状态，卡片像其他控件一样报告点击。

## 传输状态

一张卡片可以经历完成、上传中、处理中和失败。页面保存当前状态；卡片负责绘制，点击则交给页面的下一步。

```go
card.Reset().ID(item).Title("product-demo.mov").Meta("正在上传 · 64%").File()
card.Uploading(0.64)
card.OnClick(m.next)
card.View("product-demo.mov").FillWidth()
```

## 尺寸与方向

`Small` 适合紧凑列表；`Vertical` 把图片叠在标题上方，适合封面。图片卡片与文件卡片共用同一套状态。

```go
demo.small.Reset().Title("release-notes.md").Meta("18 KB · Markdown").File().Small()
demo.cover.Reset().Title("cover.png").Meta("1200 × 1200").Image().Idle().Vertical()
```

## 操作与分组

`Action` 挂上一个带图标的有名操作；返回 true 时由调用方把该行从列表里移除。`Group` 把多个附件排成一行。

```go
group.Add().Title(name).Meta("18 KB").File().
    Action(removeID, "移除", crossIcon, m.remove)
```

## 失败

`Failed` 把卡片变成错误表面；配一个重试操作，而不是静默失败。

```go
demo.failed.Reset().Title("cover.png").Meta("上传失败").
    Image().Failed().Vertical().
    Action(retryID, "重试", retryIcon, m.retry)
```
