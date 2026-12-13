---
title: 命令面板
description: 受控查询、分组结果与键盘提示的命令面板。
---

命令面板接收查询并展示匹配的命令：页面负责过滤、分组与标记结果，控件绘制输入行、分组标签、快捷键与空状态。它从不自己搜索。

## 命令搜索

```go
panel.Clear()
panel.Group("建议")
panel.Results = append(panel.Results, command.Result{
    ID: item, Label: "打开工作区", Shortcut: "⌘O",
})
command.View("命令", panel).FillWidth().Height(270)
```

## 对话框尺寸

以对话框形式呈现时使用更宽松的行高，选中行仍是调用方状态。

```go
panel.Results = append(panel.Results, command.Result{Kind: command.ResultSeparator})
```

## 空结果

`Empty` 直接说明没有匹配项，而不是伪造列表；输入行仍可编辑。

```go
panel.Empty("没有找到命令")
```
