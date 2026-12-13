---
title: 键帽
description: 按内容测量的键帽与快捷键组合。
---

`Kbd` 把按键或快捷键显示在它所执行的动作旁边。键帽按标签测量宽度，所以 `⌥ Option` 这样的长名字也读得清，整行不会被撑开。

## 快捷键

按按下顺序传入按键，每个键都是一个独立键帽，组内间距和周围文字保持一致。

```go
ui.Text("打开命令面板").Muted()
ui.Kbd("⌘", "⇧", "P")
```

## 常用按键

单键和长标签共用同一套键帽度量；放进 flow 里，窄列可以自然换行。

```go
ui.Flow().Gap(10).Children(func() {
    ui.Kbd("Esc")
    ui.Kbd("Enter")
    ui.Kbd("Space")
    ui.Kbd("⌥ Option")
})
```
