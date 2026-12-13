---
title: Graph
description: A backlink graph the application simulates, with hover, drag, pan and zoom.
---

A graph draws notes and their links as a force simulation. The application owns the nodes, the links and the simulation; the component runs the layout, paints it and reports the node under the pointer.

## Vault

The whole vault is one simulation: every resolved note and every link. Hover highlights the neighbours, dragging a node reheats the layout, and the wheel zooms around the pointer.

```go
demo.sim = components.NewGraphSim(len(demo.nodes), links)
components.PaintGraph(canvas, theme, bounds, demo.sim, demo.nodes, demo.view,
    components.GraphOptions{Nodes: nodeList, SurfaceID: surface})
```

## Local neighborhood

A local graph is the same component over a smaller simulation: the application extracts a two-hop neighborhood around the current note and hands that in.

```go
keep := graphNeighborhood(len(labels), links, currentNote, 2)
local := components.NewGraphSim(len(keptNodes), keptLinks)
```

## Interaction

Hover selects neighbours, a drag moves a node and keeps the layout warm so the neighbours give way, dragging the background pans, and the wheel zooms. Arrow keys step between neighbours while a node has focus.

```go
if node, ok := event.Target.In(nodeList); ok {
    demo.drag = node
    demo.sim.SetFixed(node, x, y)
    demo.sim.Reheat(0.3)
}
```
