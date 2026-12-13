---
title: Comment
description: A comment with an avatar, author, time, body, actions and nested replies.
---

A comment is one node in a discussion. The body is plain layout, the actions are the page's own buttons, and replies are comments the page declares again inside `Replies` — so a thread of any depth is the same function.

## One comment with a reply

`Spec` carries the avatar, the author and time, the content, and two optional functions: `Actions` declares the row of buttons, `Replies` declares the comments below.

```go
comment.View(comment.Spec{
    Avatar: &m.avatar, Author: "Ada", Time: "2h ago", Content: "Looks good to me.",
    Actions: m.actions, // declares the Reply and Like buttons
    Replies: m.replies, // declares comments in turn
}).FillWidth()
```

## Actions

The buttons belong to the page, not the comment: the comment reports no callback of its own. Put the actions you want there and handle their clicks as usual.

```go
ui.Button("Reply").Ghost().Small()
if ui.Button("Like").Ghost().Small().Clicked() {
    m.liked++
}
```

## Replies

`Replies` is another function that declares comments; nesting is recursion, not a tree widget. Keep the indentation coming from the layout so the thread reads as one conversation.
