---
title: 列表
description: 虚拟化列表：多选、吸顶分组、拖动排序与横向滚动。
---

列表只渲染屏幕内的行，数据由调用方持有，所以很长的文件或日志列表依然轻。选择、排序和吸顶标题由列表处理，调用方保存数据和选中的 key。

## 行

行就是普通布局：名称撑满、大小与时间是固定列。`RowWidth` 让表头和行一起横向滚动。

```go
m.files.Key = func(i int) int { return files[i].ID }
m.files.Header = func(i int) bool { return files[i].Header }
m.files.Selection = &m.selection
m.files.RowWidth = 640
ui.List(&m.files, len(files), func(row ui.ListRow) {
    item := files[row.Index]
    if item.Header {
        row.Element.Height(32).PadX(8).Background(theme.Muted)
        ui.Text(item.Name).Bold()
        return
    }
    row.Element.Height(32).PadX(8).Gap(8).Items(ui.Center)
    ui.Text(item.Name).Grow(1).Ellipsis()
    ui.Text(item.Size).Width(90).TextEnd().Muted()
    ui.Text(item.Date).Width(150).TextEnd().Muted()
}).Label("文件").Grow(1)
```

## 选择

`Selection` 是调用方的模型，列表负责写入。`row.Selected()` 告诉这一行是否要画选中表面。

```go
m.files.Selection = &m.selection
if row.Selected() {
    row.Element.Background(theme.Accent)
}
```

## 分组与排序

`Header` 把一行标记为分组标题，滚动时标题留在顶部、行从下面穿过。`Reorder` 把拖动变成对调用方 key 的移动。

```go
m.files.Header = func(i int) bool { return files[i].Header }
m.files.Reorder = m.reorder
```
