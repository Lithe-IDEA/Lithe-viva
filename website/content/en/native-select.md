---
title: Native Select
description: A select trigger whose popup lifecycle the operating system owns.
---

A native select looks like the select control but hands the popup to the platform: the menu is the system's, and the page only sees the chosen value and the open snapshot.

## System popup

`ui.Select` with an owned string; the label and hint live on the trigger, the popup is the platform's.

```go
ui.Select(&m.environment, []string{"Development", "Staging", "Production"}, nil).
    Label("Environment").Hint("Choose environment").FillWidth()
```

## States

The same trigger in the states a form needs: compact, invalid while nothing is chosen, and disabled as a whole.

```go
ui.Select(&m.region, regions, nil).Label("Region").Placeholder("Select a region").Small().FillWidth()
ui.Select(&m.team, teams, nil).Label("Team").Placeholder("No team").Invalid(m.team == "").FillWidth()
ui.Select(&m.plan, plans, nil).Label("Plan").Disabled(true).FillWidth()
```
