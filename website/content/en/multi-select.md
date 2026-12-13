---
title: Multi Select
description: A searchable multi-choice picker that can create entries and remove them one by one.
---

A multi select holds several values and lets the reader change them: typing filters, a new name can be created with Enter, and every chosen tag has its own remove control. The value list is the page's.

## Select and create

`AllowCreate` turns the query into a new option; `Open` starts the picker expanded for a static page.

```go
tags := &multiselect.State{AllowCreate: true, MatchCaseInsensitive: true, Open: true}
picker := multiselect.New(tags)
picker.View(multiselect.Spec{
    Label: "Tags", Placeholder: "Select or create tags",
    Options: m.options, Removes: m.removes,
}).FillWidth()
```

## Disabled

A disabled picker keeps its tags visible and refuses edits, expansion and removal.

```go
picker.Disabled(true)
```
