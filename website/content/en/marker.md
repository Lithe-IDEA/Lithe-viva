---
title: Marker
description: Light metadata marks for grouping and timelines.
---

A marker labels a position in content: when something was updated, which release channel it came from, what is running now. It is lighter than a heading and narrower than a card.

## Metadata

The usual marker puts an icon and a short label on one line. A nil icon paints nothing, so a text-only marker is the same call.

```go
m.marker.Reset().Icon(m.clockIcon).Label("Updated 2 minutes ago")
m.marker.View("Updated 2 minutes ago")
```

## Separator and border

`Separator` centers the label between two rules and is the timeline divider. `Border` draws a rule below the marker when a section starts there.

```go
m.markers[1].Reset().Separator().Label("October 2026")
m.markers[1].View("October 2026")
m.markers[2].Reset().Border().Icon(m.clockIcon).Label("Release channel")
m.markers[2].View("Release channel")
```

## Progress

`Progress` replaces the icon with a spinner. The caller owns the phase and schedules the next frame; the marker never starts a timer on its own.

```go
m.marker.Reset().Progress(m.phase).Label("Thinking")
m.marker.View("Thinking")
```
