---
title: 差异对比
description: 两栏对齐的代码比较，右侧可原生编辑。
---

差异对比逐行展示两个版本并标出改动：本地新增为绿色，服务端删除为红色，两侧行号保持对齐。右栏可以保持可编辑，页面因此能就地修正冲突。

## 两栏

```go
m.diff.Snapshot.Server = server
m.diff.Snapshot.Local = local
ui.Column().Height(320).Children(func() {
    codeeditor.View("server.conf", &m.diff).FillWidth()
})
```

## 对齐

即使一侧行数更多，两栏也保持对齐：空行占住位置，差异才一眼可读。
