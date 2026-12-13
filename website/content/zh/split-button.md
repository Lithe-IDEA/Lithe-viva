---
title: 分离按钮
description: 主操作与菜单触发器合并在一个控件里，焦点和名称各自独立。
---

当某个操作是明确的默认动作、另有几个相关操作偶尔使用，分离按钮就是合适的控件。左侧执行主操作，右侧展开菜单：它们共用一块表面，但键盘焦点、命中区域和无障碍名称彼此独立。

## 两个热区

声明两个 id 和标签。`Chosen` 返回被激活的是哪一个，各自代表什么由调用方决定。

```go
d := ui.SplitButton(ui.SplitButtonSpec{
    PrimaryID: m.saveID, MenuID: m.moreID,
    Label: "保存", MenuLabel: "更多保存操作",
    Open: m.menuOpen,
})
if id, ok := d.Chosen(); ok {
    switch id {
    case m.saveID:
        m.saved++
    case m.moreID:
        m.menuOpen = !m.menuOpen
    }
}
```

## 展开状态

`Open` 是调用方持有的状态，菜单可以跨帧保持展开，动作执行后再收起。结果写在控件旁边，不要塞进控件内部。

```go
status := "主操作：保存 · 菜单：收起"
if m.saved > 0 {
    status = "主操作已触发"
}
if m.menuOpen {
    status += " · 菜单：展开"
}
ui.Text(status).Muted()
```
