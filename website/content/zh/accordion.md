---
title: 折叠组
description: 多段折叠内容，展开状态由调用方持有。
---

折叠组把一组标题叠在一起，每个标题展开一段内容。展开状态保存在页面里，可以是一组位标记，也可以是一个面板状态；组件负责绘制展开控件并报告变化。

## 常见问题

最普通的列表：点击标题切换这一段，旁边的段落保持不动。

```go
for index := range m.faq.Open {
    m.faq.Open[index] = m.open & (1 << index) != 0
}
ui.Accordion(&m.faq, m.items)
```

## 禁用

禁用的折叠组保留所有标题和内容，但任何一段都不展开。

```go
m.faq.Disabled = true
ui.Accordion(&m.faq, m.items)
```

## 面板

`Style: AccordionPanel` 把列表变成带边框的面板：标题前有展开三角，内容在着色表面上。单项可以禁用，也可以在标题末尾放附加文字。

```go
m.panel.Style = ui.AccordionPanel
ui.Accordion(&m.panel, m.panelItems)
```

## 简洁面板与右侧图标

`Borderless` 去掉边框和圆角；`IconRight` 把三角放到标题行末尾。

```go
m.panel.Borderless = true
m.panel.IconRight = true
ui.Accordion(&m.panel, m.panelItems)
```

## 嵌套与隐藏图标

面板的内容里可以再放一个折叠组；标题本身已经清楚时，`NoIcon` 可以按项去掉三角。

```go
ui.Accordion(&m.nested, m.nestedItems)
m.noIcon.NoIcon = true
ui.Accordion(&m.noIcon, m.noIconItems)
```
