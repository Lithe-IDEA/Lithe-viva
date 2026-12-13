---
title: Questionnaire
description: A question card whose answers and navigation the caller keeps.
---

A questionnaire shows one question with its choices and a Back/Skip/Continue row. The answers and the step are page state; the card never hides an answer, so the page can validate or restore it.

## Single choice

```go
question := questionnaire.New().
    Progress("Question 2 of 5").
    Title("What should Viva optimize first?").
    Single().
    Choice(m.choiceIDs[0], "Low memory", m.answer == 0, m.choose[0]).
    Choice(m.choiceIDs[1], "Fast startup", m.answer == 1, m.choose[1])
```

## Multiple choice

`Multiple()` turns the choices into toggles; each one has its own caller-owned bool, so a partially answered question stays visible.

```go
question.Multiple().
    Choice(m.choiceIDs[0], "Low memory", m.memory, m.toggle[0])
```

## Navigation

`Back`, `Skip` and `Continue` take stable IDs and page callbacks — the card does not decide whether an answer is required.
