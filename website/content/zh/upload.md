---
title: 上传
description: 拖放区与文件选择，报告读者选中的文件。
---

上传负责收集文件而不拥有文件：文件列表由页面维护，拖放区报告到达的文件，删除某行报告索引。控件从不读取文件内容。

## 文件

```go
m.upload = upload.New()
m.upload.View("附件", upload.Spec{
    Items: m.files, Multiple: true, Accept: []string{".png", ".jpg"},
}).FillWidth()
for _, file := range m.upload.Added() {
    m.files = append(m.files, upload.Item{Name: file.Name(), Size: file.Size()})
}
if index, ok := m.upload.Removed(); ok {
    m.files = slices.Delete(m.files, index, index+1)
}
```

## 约束

`Multiple` 与 `Accept` 决定选择器与拖放过滤。页面仍要再校验一次：拖进来的文件可能不在选择器允许的范围内。
