---
title: Slider Marks
description: A slider whose scale is labelled with marks.
---

Slider marks add named stops under a slider: quality levels, cache sizes, a few meaningful values. The marks are labels on the same range, not extra controls.

## Marks

`Marks` takes the value and the label for each stop; `Step` makes the thumb land on them.

```go
// m.marks is a []ui.SliderMark kept in the model.
ui.Slider(&m.quality).Range(0, 100).Step(25).Marks(m.marks)
```

## Choosing stops

Keep marks on the values the page actually supports. A mark on a value the step cannot reach is a promise the slider cannot keep.
