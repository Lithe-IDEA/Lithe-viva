---
title: Combobox
description: An editable picker whose query, open and selected state the caller keeps.
---

A combobox combines a text field and a list: typing filters the options, clicking the field opens them, and choosing one writes the value back. The page owns the query, the open state and the selection, which is why the control never reaches for a registry.

## Framework

```go
combo := ui.Combobox(&m.target, targets, nil, "Framework").Clearable()
combo.Describe(func(index int) ui.ComboboxOption {
    return ui.ComboboxOption{Detail: m.hints[index]}
})
```

## Empty results

`Empty` replaces the list with a stated message when nothing matches; the query stays editable so the reader can back out of it.

```go
combo = combo.Empty("No matching frameworks").InitiallyOpen(true).InitialQuery("mobile")
```

## Invalid

`Invalid` marks the field while leaving the options available — the reader can correct the value from the list.

```go
combo = combo.Invalid(true).InitiallyOpen(true)
```

## Chips

The multi-select form shows the chosen values as removable chips and wraps them; each chip has its own remove hit.

```go
ui.MultiSelect(&m.tags).Options(options).FillWidth()
```
