---
title: 自动补全
description: 输入时提示已知取值的文本域。
---

自动补全随输入缩小已知列表。选中一项会写回文本域；文本仍是页面的字符串，未知值同样允许，除非页面拒绝。

## 提示

```go
m.host = autocomplete.New()
m.host.View(&m.hostField, "主机", "主机名", autocomplete.Spec{Options: m.known})
if option, ok := m.host.Chosen(); ok {
    // 文本域里已经是 option
    m.connect(option)
}
```

## 候选项

`Options` 是能提示的取值。只给页面现在处理得了的值；提示一个随后校验失败的值，比没有提示更糟。
