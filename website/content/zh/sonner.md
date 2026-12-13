---
title: 通知堆栈
description: 由调用方管理生命周期的通知堆栈。
---

通知堆栈把多条通知叠在一起：最新的在前，旧的折叠在后面，指针停留时整个堆栈展开。过期与动画由页面负责。

## 单条通知

```go
if !m.seeded {
    m.toaster.ShowAction("项目已保存", "所有本地更改均已写入。", ui.ToastSuccess, "查看")
    m.seeded = true
}
ui.Toasts(&m.toaster)
```

## 折叠堆栈

三条通知以很小的偏移叠在一起，不展开也能看到数量。

## 展开堆栈

`Expanded` 让静态页面保持展开，交互页面里由指针停留触发。是否展开由页面设置，控件不替页面决定。

```go
m.toaster.Expanded = true
```
