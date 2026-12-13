---
title: Labeled Divider
description: A divider with a word in it, for sign-in alternatives and sections.
---

A labeled divider separates two blocks and names the relationship: the "or" between two ways to sign in, a small heading between groups. The label can be centred or aligned to the start.

## Centred label

`divider.Spec{}` centres the word between two rules — the usual sign-in alternative.

```go
divider.View("or", divider.Spec{})
```

## Start-aligned

`Align: divider.Start` puts the word at the start when it introduces a section rather than joining two equal options.

```go
divider.View("Advanced", divider.Spec{Align: divider.Start})
```
