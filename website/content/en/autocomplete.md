---
title: Autocomplete
description: A text field that suggests known values while the reader types.
---

Autocomplete narrows a known list as the reader types. Choosing an option writes it into the field; the text remains the page's string, and an unknown value is still allowed unless the page rejects it.

## Suggesting

```go
m.host = autocomplete.New()
m.host.View(&m.hostField, "Host", "Hostname", autocomplete.Spec{Options: m.known})
if option, ok := m.host.Chosen(); ok {
    // the field already holds option
    m.connect(option)
}
```

## Options

`Options` is what the field can suggest. Offer values the page can handle right now; a suggestion that later fails validation is worse than no suggestion.
