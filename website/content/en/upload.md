---
title: Upload
description: A drop area and file picker that report the files the reader chose.
---

An upload collects files without owning them: the page lists the files, the drop area reports what arrived, and removing a row reports the index. The control never reads file contents.

## Files

```go
m.upload = upload.New()
m.upload.View("Attachments", upload.Spec{
    Items: m.files, Multiple: true, Accept: []string{".png", ".jpg"},
}).FillWidth()
for _, file := range m.upload.Added() {
    m.files = append(m.files, upload.Item{Name: file.Name(), Size: file.Size()})
}
if index, ok := m.upload.Removed(); ok {
    m.files = slices.Delete(m.files, index, index+1)
}
```

## Constraints

`Multiple` and `Accept` shape the picker and the drop filter. Validate again in the page: a drop can carry a file the picker would not offer.
