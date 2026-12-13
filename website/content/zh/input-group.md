---
title: 输入组
description: 输入快照与文本、按钮、键帽等附加槽的组合。
---

输入组在文本域周围放固定部件：协议前缀、清除按钮、键帽提示、加载指示。字段仍是页面的 `ui.Field`；输入组只负责组合周围的槽位。

## 域名

```go
group := inputgroup.New(&m.field).
    FieldID(id).
    Placeholder("project-name").
    Prefix("https://").
    Action(clearID, crossIcon, "清除域名", m.clear)
group.View("项目域名").FillWidth()
```

## 块级附加项

`Multiline` 让字段更高，`BlockStart` 加块级标签，`BlockKbd` 加键帽提示——这些部件放不进内联行。

```go
group := inputgroup.New(&m.field).Multiline().
    BlockStart("发布说明").BlockKbd("⌘↵")
```

## 按钮与加载

`Action` 加一个紧凑图标按钮（切换密码可见），`Spinner` 在附加槽里显示进行中的工作。

```go
group := inputgroup.New(&m.field).
    Action(revealID, eyeIcon, "显示密码", m.reveal).
    Small()
```

## 状态

禁用的快照保留输入组结构并去掉交互；无效字段标出整组，但不移动附加槽。
