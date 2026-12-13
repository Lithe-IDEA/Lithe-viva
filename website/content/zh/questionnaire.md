---
title: 问卷
description: 由调用方持有答案与导航状态的问卷题目。
---

问卷展示一道题、它的选项以及「上一步/跳过/继续」一行。答案与步骤是页面状态；卡片从不隐藏答案，页面因此可以校验或恢复。

## 单选题

```go
question := questionnaire.New().
    Progress("第 2 题，共 5 题").
    Title("Viva 应该优先优化什么？").
    Single().
    Choice(m.choiceIDs[0], "低内存", m.answer == 0, m.choose[0]).
    Choice(m.choiceIDs[1], "快速启动", m.answer == 1, m.choose[1])
```

## 多选题

`Multiple()` 把选项变成开关；每个选项有自己的 bool，部分作答的题目也能保持可见。

```go
question.Multiple().
    Choice(m.choiceIDs[0], "低内存", m.memory, m.toggle[0])
```

## 导航

`Back`、`Skip`、`Continue` 接收稳定 ID 与页面回调——卡片不决定这道题是否必答。
