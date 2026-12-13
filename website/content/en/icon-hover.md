---
title: Icon Hover
description: A gesture played once after a dwell, without moving layout or hits.
---

A hover gesture adds a small confirmation to an icon without turning it into a button. The pointer rests, the glyph lifts and settles, and the label, layout and hit region stay exactly where they were.

## The gesture

`BindIconHover` takes the state the caller keeps and the icon's id; `Dwell` is how long the pointer rests before the gesture starts, `Span` is how long the lift takes.

```go
icon := ui.ID()
ui.Row().Gap(12).Items(ui.Center).Children(func() {
    ui.Icon(m.moreIcon).Size(24, 24).
        Hit(icon, "More actions").
        BindIconHover(ui.BindIconHover(&m.iconHover, icon).
            Dwell(130 * time.Millisecond).Span(180 * time.Millisecond))
    ui.Text("Hover → lift → settle")
})
```

## Rules

The animation moves only the glyph. Leaving does not interrupt a gesture that already started, and the hit region never moves, so a click during the lift still lands on the icon.
