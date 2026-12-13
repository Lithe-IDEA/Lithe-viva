---
title: Overflow List
description: A row of actions that folds what does not fit into a More menu.
---

An overflow list keeps a toolbar of actions in one line at any width: the first items stay visible, the rest move behind More. The items and their actions stay the page's, and the control reports which one was chosen.

## Actions

```go
m.tools = overflowlist.New()
m.tools.View("Actions", overflowlist.Spec{Items: m.actions}).FillWidth()
if index, ok := m.tools.Clicked(); ok {
    m.run(m.actions[index])
}
```

## Widths

The same list in a wide, medium and narrow container keeps the order and moves items into More as the width shrinks.
