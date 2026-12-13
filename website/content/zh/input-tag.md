---
title: 标签输入
description: 收集读者输入并移除的一组短值。
---

标签输入编辑一组短值：主机、标签、收件人。输入回车添加，标签上的关闭按钮移除，切片由页面持有。

## 添加

`Added` 报告新值；把它追加到页面的切片。输入框保留光标，可以继续输入下一个。

```go
m.hosts = inputtag.New()
m.hosts.View("允许的主机", m.allowed, inputtag.Spec{Placeholder: "添加主机"}).FillWidth()
if value, ok := m.hosts.Added(); ok {
    m.allowed = append(m.allowed, value)
}
```

## 移除

`Removed` 报告被按下关闭按钮的标签索引；从同一个切片里删除它。

```go
if index, ok := m.hosts.Removed(); ok {
    m.allowed = slices.Delete(m.allowed, index, index+1)
}
```

## 重复

控件只报告输入了什么，不判断是否重复。追加之前按页面的策略检查，集合才有意义。
