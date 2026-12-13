---
title: Mentions
description: A text field that suggests people when the reader types @.
---

Mentions adds an `@` picker to a message field. Typing `@` narrows the options; choosing one inserts the name into the text and leaves the caret ready to continue. The text stays a normal string the page owns.

## Mentioning

```go
m.mentions = mentions.New()
m.mentions.View(&m.message, "Message", "Write a message", mentions.Spec{Options: m.people})
if option, ok := m.mentions.Chosen(); ok {
    // the field already holds "@Ada "
    m.notify(option)
}
```

## Options

`Options` is the candidate list. Keep it to people who can actually be mentioned in this context, so the popup never offers a name the page would reject.
