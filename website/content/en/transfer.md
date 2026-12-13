---
title: Transfer
description: Two lists that move items between each other.
---

A transfer edits a selection by moving items: hosts to enable, permissions to grant. The page owns the full item slice and the target list; the control reports that something moved.

## Moving items

```go
m.moves = transfer.New()
m.moves.View("Hosts", transfer.Spec{
    Items:  m.hosts,
    Titles: [2]string{"Available", "Selected"},
}).FillWidth()
if m.moves.Changed() {
    // items moved
}
```

## What belongs on which side

Keep the split in the model, not in the control: an item's target flag decides which list shows it, so the same data drives the transfer and the rest of the page.
