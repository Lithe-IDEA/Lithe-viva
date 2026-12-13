---
title: Radio Group
description: A caller-owned single choice, laid out vertically or horizontally.
---

A radio group picks exactly one option. The value belongs to the caller and the group handles the keyboard and the focus, so arrow keys move the selection the same way inside a form and on a settings page.

## Vertical

The vertical group is the form default: one option per row, with a label the reader can compare.

```go
ui.RadioGroup().Children(func() {
    ui.Radio(&m.plan, "Personal", "Personal")
    ui.Radio(&m.plan, "Team", "Team")
    ui.Radio(&m.plan, "Enterprise", "Enterprise")
})
```

## Horizontal

`FocusGroup(ui.FocusHorizontal)` lays the options in a row and keeps the arrow keys moving along it. Use it for short lists that fit a filter bar.

```go
ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(func() {
    ui.Radio(&m.plan, "Personal", "Personal")
    ui.Radio(&m.plan, "Team", "Team")
    ui.Radio(&m.plan, "Enterprise", "Enterprise")
})
```

## Invalid and disabled

The page `Radio` marks validation per control, so a per-option invalid state needs the canvas group: pass the option's `Invalid` and `Disabled` flags when the group is built.

```go
options := [3]components.RadioOption{
    {ID: radioGroupItem.At(0), Label: "Personal"},
    {ID: radioGroupItem.At(1), Label: "Team", Invalid: true},
    {ID: radioGroupItem.At(2), Label: "Enterprise", Disabled: true},
}
group := components.BeginRadioGroup(canvas, theme, slot.Rect(), options[:], radioGroupItem.At(int(m.plan)))
group.Paint()
```
