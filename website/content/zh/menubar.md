---
title: 菜单栏
description: 持久菜单栏，弹出内容由调用方描述。
---

菜单栏固定在窗口顶部，承载应用的菜单：文件、视图、帮助。页面描述每个触发器和下面的条目；菜单栏负责打开状态、键盘遍历，以及复选与危险条目的语义。

## 文件菜单

```go
bar.Trigger(file, "文件").
    Item(newWindow, "新建窗口").Shortcut("⌘N").
    Item(showGrid, "显示网格").Checkbox(m.showGrid).
    Separator().
    Item(delete, "删除工作区").Destructive()
```

## 条目状态

`Checkbox` 反映并切换页面值；`Destructive` 给会删除东西的条目上色；禁用整个菜单栏时每个触发器仍可见但惰性。

```go
bar.Trigger(view, "视图").Item(reload, "重新加载")
```

## 打开状态

打开哪个菜单由调用方持有：菜单栏报告它打开了哪个触发器，页面也可以直接指定——条目状态示例就是这么做的。
