---
title: Editable Tabs
description: A closable, addable and scrollable tab strip for editors and terminals.
---

An editable tab strip behaves like the tabs of an editor: each tab can be closed, a plus adds one, and a long strip scrolls while keeping the active tab in view. The tab list, the active index and the titles are page state.

## Close and add

```go
strip := m.strip.View("Sessions", &m.active, editabletabs.Spec{
    Tabs: m.tabs, Addable: true,
    CloseLabel: "Close", AddLabel: "Add tab",
})
if i, ok := m.strip.Closed(); ok {
    m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
}
if m.strip.Added() {
    m.tabs = append(m.tabs, editabletabs.Tab{Title: m.nextTitle()})
}
```

## Overflow

A strip narrower than its tabs scrolls with the wheel and pulls the active tab into view; the page keeps the same tab list.

```go
strip.Width(320)
```

## Fixed tabs

A tab without a close action is fixed: the page omits it from removal, and the strip draws no close button for it.
