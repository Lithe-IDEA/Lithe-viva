---
title: 列宽调整
description: 拖动分隔线调整相邻两列，双击按内容自适应。
---

列宽调整让读者设置类表行的宽度。拖动分隔线移动两列边界；双击让左列按内容自适应。宽度保存在页面的切片里。

## 宽度

```go
m.columns.Widths = m.columnWidths
columnresize.View("File list", &m.columns).FillWidth().Height(180)
```

## 调整

只有分隔线是命中区域，单元格内的点击不会启动调整。模型里保留最小宽度：被拖到零的列再也抓不住。
