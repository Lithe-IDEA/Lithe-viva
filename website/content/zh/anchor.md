---
title: 锚点
description: 页面目录，当前章节由页面保存。
---

锚点列出当前页面的章节并标出读者位置。点击条目会报告索引；滚动到对应章节是页面的工作，控件本身从不改变滚动位置。

## 本页内容

`Active` 标出当前章节。页面根据滚动位置和 `Clicked` 更新它。

```go
m.toc = anchor.New()
m.toc.View("本页内容", anchor.Spec{Items: m.sections, Active: m.section})
if index, ok := m.toc.Clicked(); ok {
    m.section = index
    // 把页面滚动到 m.sections[index]
}
```

## 常驻行为

锚点是窄栏，可以放在粘性侧边栏里，页面内容从下面滚过。列表保持简短：每个能到达的标题一条。
