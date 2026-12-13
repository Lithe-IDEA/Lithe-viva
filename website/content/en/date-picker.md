---
title: Date Picker
description: A date field that opens a month calendar with range limits and keyboard selection.
---

A date picker shows the chosen date on a button and opens a calendar below it. The calendar lands on the selected date (or today), the arrows move by day, PageUp/PageDown change the month and Enter selects. The date is the page's value.

## Choosing a date

```go
m.due = datepicker.New().Placeholder("Pick a date")
m.due.View("Due date", &m.date).Width(220)
```

## Limited range

`Min` and `Max` dim the days outside the range and refuse them; `FirstWeekday` sets where the week starts.

```go
m.start = datepicker.New().Min(m.today).Max(m.nextMonth)
```

## Keyboard

The calendar keeps focus on one day; moving with the arrows never selects, Enter does. That keeps a mistake recoverable.
