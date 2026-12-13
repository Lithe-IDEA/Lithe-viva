---
title: Bubble
description: Chat messages from either side, with variants and a reaction line.
---

A bubble shows one chat message. It sits at the start of the row for the other side and at the end for the reader, takes its own width for short messages and wraps long ones, and can carry a reaction line under it.

## Conversation

```go
ui.Bubble("The preview is updated — can you see the new state?", ui.BubbleSecondary).Self(ui.Start)
ui.Bubble("Yes, it reads clearly in light and dark.", ui.BubbleTinted).Self(ui.End)
```

## Variants

`BubbleSecondary`, `BubbleOutline` and `BubbleDestructive` distinguish the message's role: context, a quoted answer, or a blocked result.

```go
ui.Bubble("Release blocked: the signing configuration is missing.", ui.BubbleDestructive).Self(ui.Start)
```

## Reactions

A reaction is the page's own text with a hit; the bubble itself never owns interactive state.
