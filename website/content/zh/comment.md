---
title: 评论
description: 评论：头像、作者与时间、正文、操作按钮和嵌套回复。
---

评论是讨论里的一个节点。正文是普通布局，操作是页面自己的按钮，回复则是页面在 `Replies` 里继续声明的评论——所以任意深度的对话都是同一个函数。

## 一条带回复的评论

`Spec` 带头像、作者与时间、正文，以及两个可选函数：`Actions` 声明按钮行，`Replies` 声明下面的评论。

```go
comment.View(comment.Spec{
    Avatar: &m.avatar, Author: "Ada", Time: "2 小时前", Content: "看起来没问题。",
    Actions: m.actions, // 声明“回复”“赞”按钮
    Replies: m.replies, // 继续声明回复的评论
}).FillWidth()
```

## 操作

按钮属于页面而不是评论：评论本身不报告回调。需要哪些操作就声明哪些，点击处理照常写。

```go
ui.Button("回复").Ghost().Small()
if ui.Button("赞").Ghost().Small().Clicked() {
    m.liked++
}
```

## 回复

`Replies` 是另一个声明评论的函数；嵌套就是递归，不是树控件。缩进交给布局，整段对话才读成一个整体。
