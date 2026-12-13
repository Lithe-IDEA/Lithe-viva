---
title: Select Groups
description: A select whose options are split into labelled groups.
---

Select groups keeps one flat list of values but shows it in labelled sections: recent hosts, then all hosts. The groups are ranges into the same slice, so the value and the index model do not change.

## Groups

`ui.SelectGroups` takes the labels and the index each group starts at.

```go
// m.groups is a []ui.SelectGroup kept in the model:
// {Label: "Recent", From: 0}, {Label: "All hosts", From: 2}
ui.Select(&m.host, m.hosts, nil, ui.SelectGroups(m.groups))
```

## Order

The groups must start at increasing indices and cover the list in order; a gap or an overlap would make the visible sections lie about the model.
