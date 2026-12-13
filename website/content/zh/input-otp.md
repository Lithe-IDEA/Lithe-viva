---
title: 验证码输入
description: 分组验证码槽，支持选择、输入法组合与活动光标快照。
---

验证码输入把一段短数字收进独立的槽位。输入自动前进，退格删除，方向键与点击移动活动槽；桌面端由平台文本服务管理光标与输入法。

## 六位验证码

`Value` 保存验证码，`ActiveSlot` 说明光标在哪，`Focused`/`ShowCaret` 在没有平台文本服务时展示状态。

```go
view.Value(code).Focused().ShowCaret().ActiveSlot(m.slot)
view.View("Verification code")
```

## 状态

`Invalid` 标出被拒绝的验证码；`Select` 与 `Composition` 在槽内展示选区与输入法组合。

```go
view.Value(code).Invalid().Focused().
    ActiveSlot(0).Select(1, 3).Composition(3, 5)
```

## 编辑

接上文本服务后，`Editable` 把槽位连接到一个编辑器：只接受数字、最多六位，方向键在槽间移动。

```go
view.Editable()
view.Bind(&m.field, m.editor)
```
