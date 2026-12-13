---
title: 表格
description: 紧凑、可选择的原生数据表格。
---

表格在固定列下展示记录行。数据与选择都归页面所有；表格负责列布局、列宽、表头、页脚与复选框。

## 行与列

`TableRows` 每个列一个切片；`Columns` 设置标题、宽度与对齐。宽度为 0 的列拿走剩余空间。

```go
bills := ui.TableRows{
    {"设计系统", "已支付", "¥ 2,400"},
    {"桌面构建", "处理中", "¥ 860"},
    {"性能审计", "待付款", "¥ 1,280"},
}
columns := []style.TableColumn{
    {Title: "项目", Width: 112, Alignment: style.TableAlignLeft},
    {Title: "状态", Width: 88, Alignment: style.TableAlignCenter},
    {Title: "金额", Alignment: style.TableAlignRight},
}
ui.Table(&m.table, ui.TableSpec{Columns: columns, Source: &bills})
```

## 选择与复选框

`Selection` 让读者用 Shift 与主修饰键选择多行；`Checkboxes` 增加一列，显示并修改同一个选择。表头复选框可全选，部分选中时显示为半选。

```go
ui.Table(&m.table, ui.TableSpec{
    Columns: columns, Source: &bills,
    Checkboxes: true, Selection: &m.chosen,
    SelectAllLabel: "全选", SelectRowLabel: "选择此行",
})
```

## 过滤

`Filterable` 在列头末尾加漏斗按钮；`Filtered` 表示该列已过滤，`FilterClicked` 报告是哪一列请求打开菜单。

```go
columns[1].Filterable, columns[1].Filtered = true, m.statusFiltered
if column, ok := table.FilterClicked(); ok {
    // 为该列打开页面自己的筛选菜单
}
```

## 溢出

放不下的单元格以省略号结尾。`FitHeadings` 让定宽列至少长到放得下自己的表头。

```go
ui.Table(&m.table, ui.TableSpec{Columns: columns, Source: &bills, FitHeadings: true})
```
