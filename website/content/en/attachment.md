---
title: Attachment
description: File and image attachments with size, orientation and transfer states.
---

An attachment shows a resource the page already owns: a file card, a thumbnail-style image card, or a row of them. Progress and failure are caller state, so the card reports clicks like any other control.

## Transfer states

One card can move through complete, uploading, processing and failed. The page keeps which state is current; the card draws it and its click is the page's next step.

```go
card.Reset().ID(item).Title("product-demo.mov").Meta("Uploading · 64%").File()
card.Uploading(0.64)
card.OnClick(m.next)
card.View("product-demo.mov").FillWidth()
```

## Sizes and orientation

`Small` fits a dense list; `Vertical` stacks the image above its title for a cover. Image cards use the same states as file cards.

```go
demo.small.Reset().Title("release-notes.md").Meta("18 KB · Markdown").File().Small()
demo.cover.Reset().Title("cover.png").Meta("1200 × 1200").Image().Idle().Vertical()
```

## Actions and groups

`Action` attaches a named action with an icon; returning true removes the row from the caller's list. `Group` lays several attachments in one row.

```go
group.Add().Title(name).Meta("18 KB").File().
    Action(removeID, "Remove", crossIcon, m.remove)
```

## Failed transfers

`Failed` turns the card into an error surface; pair it with a retry action instead of a silent failure.

```go
demo.failed.Reset().Title("cover.png").Meta("Upload failed").
    Image().Failed().Vertical().
    Action(retryID, "Retry", retryIcon, m.retry)
```
