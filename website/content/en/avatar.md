---
title: Avatar
description: Profile pictures with initials as fallback, a status dot and overlapping groups.
---

An avatar stands for a person or a team. Initials and generated tints cover the case where there is no picture; a status dot says whether the person is around.

## Single

A single avatar carries the name next to it. Set the diameter once; the fallback initials and the status dot scale with it.

```go
demo.single.Reset().Initials("SK").Name("Skyler").Tint(theme.Primary).Diameter(64).Online()
demo.single.View("Skyler").Size(64, 64)
```

## Sizes and fallbacks

Three sizes cover lists, rows and headers; an image replaces the initials when the application has one.

```go
demo.small.Reset().Initials("L").Name("Lin").Diameter(24).Online()
demo.standard.Reset().Initials("SK").Name("Skyler").Tint(theme.Primary).Diameter(32).Busy()
demo.large.Reset().Name("Guest").Diameter(40).Offline()
demo.photo.Reset().Image(photo).Name("Photo").Diameter(40)
```

## Group

`Group` overlaps its members with a fixed spacing and ends with a count when the list is longer than what fits.

```go
group.Reset().Diameter(40).Overlap(8)
group.Add().Initials("AD").Name("Ada").Tint(theme.Primary).Online()
group.Add().Initials("BO").Name("Bo").Tint(theme.Success)
group.AddCount("+8")
group.View("Collaborators")
```
