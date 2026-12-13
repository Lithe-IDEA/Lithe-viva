---
title: 提及
description: 输入 @ 时提示人员的文本域。
---

提及给消息输入框加上 `@` 选择器。输入 `@` 会缩小候选，选中一个后把名字插入文本，并把光标留在可继续输入的位置。文本仍是页面持有的普通字符串。

## 提及

```go
m.mentions = mentions.New()
m.mentions.View(&m.message, "消息", "写点什么", mentions.Spec{Options: m.people})
if option, ok := m.mentions.Chosen(); ok {
    // 文本里已经有 "@Ada "
    m.notify(option)
}
```

## 候选项

`Options` 是候选列表。只放当前上下文里真的可以被提及的人，弹层就不会给出页面随后会拒绝的名字。
