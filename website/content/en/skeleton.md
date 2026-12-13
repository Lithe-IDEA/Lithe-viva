---
title: Skeleton
description: A static loading placeholder with no timer behind it.
---

A skeleton stands in for content that is still loading, keeping the layout from jumping when the real content arrives. It is static by design: size and opacity are explicit, and the component starts no animation.

## Content placeholder

A title block and three text lines with decreasing widths read as a paragraph that is coming.

```go
demo.title.Reset().Block().Size(236, 22).Opacity(1)
demo.line1.Reset().Text().Size(236, 14).Radius(4).Opacity(1)
skeleton.View("Title line", &demo.title)
```

## Profile card

A circle avatar, a name line and a handle line for a list row that will become a person.

```go
demo.avatar.Reset().Circle().Size(56, 56).Opacity(1)
demo.name.Reset().Block().Size(172, 16).Opacity(1)
demo.handle.Reset().Text().Size(118, 12).Opacity(1)
```

## Explicit opacity

Opacity is a value the page writes, not a pulse it waits for. Four lines at 100%, 75%, 50% and 75% show the range the theme's surface can carry.

```go
for index, opacity := range [...]float32{1, 0.75, 0.5, 0.75} {
    demo.opacity[index].Reset().Text().Size(236, 20).Radius(5).Opacity(opacity)
}
```
