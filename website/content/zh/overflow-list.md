---
title: 折叠列表
description: 一行操作，放不下的收进「更多」菜单。
---

折叠列表让一排操作在任何宽度下都保持一行：前面的项保持可见，其余收进「更多」。操作项及其动作仍归页面所有，控件只报告选中了哪一项。

## 操作

```go
m.tools = overflowlist.New()
m.tools.View("操作", overflowlist.Spec{Items: m.actions}).FillWidth()
if index, ok := m.tools.Clicked(); ok {
    m.run(m.actions[index])
}
```

## 宽度

同一个列表在宽、中、窄容器里保持顺序，随着宽度缩小把项移入「更多」。
