---
title: Accordion
description: Several disclosure sections whose open state the caller keeps.
---

An accordion stacks headers that each open one section. The open state lives in the page, as a slice of flags or as a panel state; the component draws the disclosure and reports what changed.

## FAQ

The plain list: clicking a header toggles that section and leaves its neighbours where they are.

```go
for index := range m.faq.Open {
    m.faq.Open[index] = m.open & (1 << index) != 0
}
ui.Accordion(&m.faq, m.items)
```

## Disabled

A disabled accordion keeps every header and its content but no section opens.

```go
m.faq.Disabled = true
ui.Accordion(&m.faq, m.items)
```

## Panel

`Style: AccordionPanel` turns the list into a bordered panel: a disclosure triangle in front of each header and content on a tinted surface. Items can be disabled individually and carry trailing text.

```go
m.panel.Style = ui.AccordionPanel
ui.Accordion(&m.panel, m.panelItems)
```

## Borderless and icon right

`Borderless` drops the frame and the radius; `IconRight` puts the triangle at the end of the header row.

```go
m.panel.Borderless = true
m.panel.IconRight = true
ui.Accordion(&m.panel, m.panelItems)
```

## Nested and no icon

A panel's content can hold another accordion; `NoIcon` drops the triangle per item when the header is clear without it.

```go
ui.Accordion(&m.nested, m.nestedItems)
m.noIcon.NoIcon = true
ui.Accordion(&m.noIcon, m.noIconItems)
```
