---
title: 图谱
description: 由应用驱动模拟的双向链接图谱，支持悬停、拖动、平移与缩放。
---

图谱把笔记和链接画成一次力导向模拟。节点、边和模拟都由应用持有；组件负责运行布局、绘制，并报告指针下的节点。

## 全局

整个仓库是一次模拟：所有已解析的笔记和所有链接。悬停高亮邻居，拖动节点会重新加热布局，滚轮以指针为中心缩放。

```go
demo.sim = components.NewGraphSim(len(demo.nodes), links)
components.PaintGraph(canvas, theme, bounds, demo.sim, demo.nodes, demo.view,
    components.GraphOptions{Nodes: nodeList, SurfaceID: surface})
```

## 局部邻域

局部图谱是同一个组件套在更小的模拟上：应用围绕当前笔记抽取两跳邻域，再交给组件。

```go
keep := graphNeighborhood(len(labels), links, currentNote, 2)
local := components.NewGraphSim(len(keptNodes), keptLinks)
```

## 交互

悬停选中邻居，拖动移动节点并保持布局热度，让邻居即时让位；拖动背景平移，滚轮缩放。节点获得焦点后，方向键在邻居之间移动。

```go
if node, ok := event.Target.In(nodeList); ok {
    demo.drag = node
    demo.sim.SetFixed(node, x, y)
    demo.sim.Reheat(0.3)
}
```
