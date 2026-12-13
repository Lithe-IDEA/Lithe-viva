---
title: 徽章
description: 随内容自然伸展的状态标签。
---

徽章把短状态放在别的东西旁边：数量、状态、分类。它只是展示，不声明点击区域；需要可点击时应该用按钮或标签。

## 内容宽度

徽章按标签本身测量宽度，而不是平分整行，所以 `New`、`99+` 和一段文字长度的状态可以并排而不被拉伸。

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("New")
    ui.Badge("99+").Secondary()
    ui.Badge("已发布").Outline()
})
```

## 变体

`Default`、`Secondary`、`Danger`、`Outline`、`Ghost`、`Link` 覆盖常见状态。按含义选，不要按颜色选：危险徽章表示这个状态本身是问题。

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("Default")
    ui.Badge("Secondary").Secondary()
    ui.Badge("Danger").Danger()
    ui.Badge("Outline").Outline()
    ui.Badge("Ghost").Ghost()
    ui.Badge("Link").Link()
})
```

## 长标签

中英混排的长标签保留完整文字，空间不够时换行，而不是截断。

```go
ui.Flow().Gap(12).Children(func() {
    ui.Badge("审核中").Secondary()
    ui.Badge("这是一条长中文状态标签").Outline()
    ui.Badge("Viva 原生组件 · 已发布")
})
```
