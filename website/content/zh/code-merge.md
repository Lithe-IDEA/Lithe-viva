---
title: 三方合并
description: 三栏比较，结果为可编辑面板，动作由调用方持有。
---

三方合并把本地版本、可编辑结果和传入版本并排放在一起，冲突就地解决。接受某一侧或直接改写结果都是页面的动作；控件只报告哪一行发生了变化。

## 三栏

```go
current := []string{"head", "local", "tail"}
incoming := []string{"head", "remote", "tail"}
type mergeRow struct {
    CurrentLine, ResultLine, IncomingLine int
    CurrentChanged, IncomingChanged       bool
}
rows := []mergeRow{
    {CurrentLine: 0, ResultLine: 0, IncomingLine: 0},
    {CurrentLine: 1, ResultLine: 1, IncomingLine: 1, CurrentChanged: true},
    {CurrentLine: 2, ResultLine: 2, IncomingLine: 2},
}
```

## 解决冲突

结果栏是页面绑定的编辑器；接受 Incoming 与直接改这一行是同一种改动，何时算解决由页面决定。
