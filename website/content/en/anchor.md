---
title: Anchor
description: A page table of contents whose active section the page keeps.
---

An anchor lists the sections of the current page and marks where the reader is. Clicking an entry reports the index; scrolling to that section is the page's job, so the control never touches the scroll position itself.

## On this page

`Active` marks the current section. The page updates it from its scroll position and from `Clicked`.

```go
m.toc = anchor.New()
m.toc.View("On this page", anchor.Spec{Items: m.sections, Active: m.section})
if index, ok := m.toc.Clicked(); ok {
    m.section = index
    // scroll the page to m.sections[index]
}
```

## Sticky behaviour

The anchor is a narrow column, so it can sit in a sticky sidebar while the document scrolls under it. Keep the list short: one entry per heading the reader can reach.
