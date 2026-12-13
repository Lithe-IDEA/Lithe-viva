---
title: 通知
description: 不隐藏计时器的单条通知快照。
---

通知报告刚刚发生的事，然后消失。toaster 与生命周期都由页面持有：通知不会自己启动计时器或自动关闭，所以同一个快照易于测试，也容易保持到读者操作。

## 成功快照

```go
if !m.toastShown {
    m.toaster.ShowAction("项目已保存", "更改已安全写入本地。", ui.ToastSuccess, "查看")
    m.toastShown = true
}
ui.Toasts(&m.toaster)
```

## 语义类型

`ToastInfo`、`ToastWarning`、`ToastError` 按含义给通知上色。操作按钮可以切到下一种类型，示例就是这么做的。

```go
m.toaster.ShowAction("有可用更新", "激活操作按钮查看下一个语义类型。", ui.ToastInfo, "切换")
```

## 手势快照

`Swipe` 接收页面提供的位移；toaster 按原样绘制，不解释手势。是否关闭仍由页面决定。
