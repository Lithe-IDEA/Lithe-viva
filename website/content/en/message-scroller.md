---
title: Message Scroller
description: A message viewport with an externally controlled offset, a scrollbar and jump buttons.
---

A message scroller shows a conversation taller than its viewport and keeps the offset on the page. The wheel, the scrollbar and the earlier/later buttons all report a new offset; the control never scrolls itself.

## Message stream

```go
stream.Offset = m.offset
stream.EarlierID, stream.LaterID = earlierID, laterID
stream.ScrollbarID = barID
messagescroller.View("Message stream", &stream).FillWidth().Height(278)
```

## Near the end

The same viewport starting at an offset near the end: both buttons stay usable and each click moves the caller's offset by one page.

```go
m.offset = 72
```

## What the page owns

The offset, the labels and the rows are page state. Scroll-to-bottom is a result of the page setting the offset, not an animation the control runs when new content arrives.
