---
title: 标签
description: 短标签：状态着色、描边、三种尺寸、可关闭，也可作为开关。
---

标签标记一件事——环境、构建、分类——并且可以被移除或切换。徽章只报告状态，标签还能参与表单：调用方移除它，或翻转它的选中状态。

## 状态与描边

`ui.StatusSuccess`、`Warning`、`Danger` 按含义着色。`Outlined` 保留边框、去掉填充，适合安静地待在表格行里。

```go
tag.View("成功", tag.Spec{Status: ui.StatusSuccess})
tag.View("警告", tag.Spec{Status: ui.StatusWarning})
tag.View("危险", tag.Spec{Status: ui.StatusDanger})
tag.View("描边", tag.Spec{Outlined: true})
```

## 可关闭与可勾选

可关闭标签返回 `Closed`，由调用方从模型里删掉。可勾选标签是一个开关：调用方保存选中值，在 `Toggled` 时翻转它。

```go
if tag.View("build-01", tag.Spec{Closable: true, CloseLabel: "移除"}).Closed {
    // 从调用方的列表里移除
}
if tag.View("生产环境", tag.Spec{Checkable: true, Checked: m.production}).Toggled {
    m.production = !m.production
}
```

## 尺寸

`Small`、默认和 `Large` 会一起缩放文字、图标和关闭按钮。

```go
tag.View("small", tag.Spec{Size: tag.Small, Closable: true})
tag.View("default", tag.Spec{Closable: true})
tag.View("large", tag.Spec{Size: tag.Large, Closable: true})
```
