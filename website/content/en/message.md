---
title: Message
description: A message row with avatar, metadata and a composable body slot.
---

A message composes one line of a conversation: avatar, name, time, body and actions. The page supplies each part, so the same row carries a bubble, a quote or rich content without a second component.

## Incoming message

```go
message.View("Message", message.New().
    Name("Ari · Design").Time("09:42").Avatar("AR").
    Body("Native preview ready.").
    Actions(m.actions)).FillWidth()
```

## Both directions

`End()` mirrors the row: the avatar moves to the end and the bubble and metadata align right. Use one row per side, not one component per direction.

```go
message.View("Outgoing message", message.New().End().
    Name("You").Time("Delivered").Avatar("YO").
    Surface(ui.BubblePrimary).
    Body("Ship the compact variant.")).FillWidth()
```

## Consecutive messages

`message.Group` reserves the avatar column for the repeated rows and shows the avatar and time only on the last one, so a burst from one sender reads as one block.
