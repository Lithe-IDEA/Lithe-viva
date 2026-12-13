---
title: Color Picker
description: An HSV color draft the application owns, with drag, arrow keys, HEX input and apply/cancel.
---

A colour picker edits a draft colour: the hue strip, the saturation/brightness area, the HEX field and — optionally — an opacity bar. Nothing applies until the reader confirms, so Cancel restores the saved colour.

## Choosing a colour

```go
ui.ColorPicker(&m.picker, &m.color, "Custom color")
```

## Alpha

`ShowAlpha` adds the opacity bar and accepts `#RRGGBBAA`; the checkerboard shows what is transparent instead of guessing a background.

```go
ui.ColorPicker(&m.picker, &m.color, "Custom color").ShowAlpha(true)
```

## Apply and cancel

`Applied` reports a confirmation; the draft stays a page value in between, so a half-picked colour never reaches the document by accident.
