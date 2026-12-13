---
title: Empty
description: A centred icon, title and description for a surface with no data.
---

Empty explains why a list or page has nothing to show and what to do next. The action area is content the page declares below the description, so an empty state can offer the first step.

## Plain

The icon sits above the title, the description says what will appear here, and the page's own button goes underneath.

```go
empty.View(empty.Spec{
    Icon: folderIcon,
    Title: "No projects yet",
    Description: "Create a project to get started.",
}, m.actions).FillWidth()
```

## Boxed icon

`Boxed` puts the icon on a muted rounded square when the pattern needs more presence than a bare glyph.

```go
empty.View(empty.Spec{
    Icon: folderIcon, Boxed: true,
    Title: "No projects yet",
    Description: "Create a project to get started.",
}, m.actions).FillWidth()
```
