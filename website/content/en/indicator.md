---
title: Indicator
description: A count or status dot laid over an icon or an avatar.
---

An indicator adds a small badge to something that already exists: an icon button, an avatar, a tab. It is not a hit region of its own, so the control underneath keeps the click.

## Count

`Count` prints the number; `Max` switches to `99+` once it is exceeded.

```go
indicator.View("Inbox", indicator.Spec{Count: m.unread, Max: 99}, func() {
    ui.Button("Inbox").Icon(m.inboxIcon).IconOnly().Ghost()
})
```

## Status dot

With no count the indicator paints a dot, coloured by `Status`; use it for presence or health rather than an unread number.

```go
indicator.View("Online", indicator.Spec{Status: ui.StatusSuccess}, func() {
    avatar.View("Ada")
})
```

## Positioning

The badge sits at the top end of its child. Keep the child at least 24px so the dot does not cover the glyph.
