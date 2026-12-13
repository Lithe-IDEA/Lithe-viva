---
title: 分隔线
description: 用于分组内容的水平与垂直分隔线。
---

分隔线是一条细线，说明一组内容在哪里结束。用在同一个设置块的各行之间，或紧凑指标条之间；不要把它当装饰围在每个元素旁边。

## 水平

设置行之间的分隔线。最后一行不加线，块尾就不会多出一条。

```go
rows := [...]string{"个人资料", "通知", "外观"}
for index, label := range rows {
    ui.Text(label)
    if index < len(rows)-1 {
        ui.Divider()
    }
}
```

## 垂直

放在指标条里时，`MarginY` 让分隔线离条上下边缘留出空间，指标保持在本格居中。

```go
ui.Row().Height(96).Children(func() {
    for index, label := range labels {
        ui.Column().Grow(1).Basis(0).Center().Children(func() {
            ui.Text(label)
        })
        if index < len(labels)-1 {
            ui.Divider().MarginY(20)
        }
    }
})
```
