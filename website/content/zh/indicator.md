---
title: 角标
description: 覆盖在图标或头像上的计数或状态点。
---

角标给已经存在的元素加一个小徽标：图标按钮、头像、标签页。它本身不是命中区域，下面的控件继续接收点击。

## 计数

`Count` 显示数字；超过 `Max` 后变成 `99+`。

```go
indicator.View("收件箱", indicator.Spec{Count: m.unread, Max: 99}, func() {
    ui.Button("收件箱").Icon(m.inboxIcon).IconOnly().Ghost()
})
```

## 状态点

没有计数时角标只画一个点，颜色由 `Status` 决定；表示在线或健康状态，而不是未读数。

```go
indicator.View("在线", indicator.Spec{Status: ui.StatusSuccess}, func() {
    avatar.View("Ada")
})
```

## 定位

徽标贴在子元素的上端。子元素至少留 24px，否则点会盖住图形。
