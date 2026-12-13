---
title: Input Tag
description: A field that collects tags the reader types and removes.
---

Input tag edits a set of short values: hosts, labels, recipients. Typing adds one, the tag's close button removes it, and the page owns the slice.

## Adding

`Added` reports the new value; append it to the page's slice. The field keeps the caret for the next tag.

```go
m.hosts = inputtag.New()
m.hosts.View("Allowed hosts", m.allowed, inputtag.Spec{Placeholder: "Add a host"}).FillWidth()
if value, ok := m.hosts.Added(); ok {
    m.allowed = append(m.allowed, value)
}
```

## Removing

`Removed` reports the index of the tag whose close button was pressed; delete it from the same slice.

```go
if index, ok := m.hosts.Removed(); ok {
    m.allowed = slices.Delete(m.allowed, index, index+1)
}
```

## Duplicates

The control reports what was typed, not whether it is a duplicate. Check the page's policy before appending so the set stays meaningful.
