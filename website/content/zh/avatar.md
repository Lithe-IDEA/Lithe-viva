---
title: 头像
description: 以首字母回退、带状态点、可重叠成组的头像。
---

头像代表一个人或一个团队。首字母和生成的底色覆盖「没有图片」的情况；状态点说明这个人当前是否在线。

## 单人

单人头像旁边通常带名字。直径设置一次，回退首字母和状态点会随它缩放。

```go
demo.single.Reset().Initials("SK").Name("Skyler").Tint(theme.Primary).Diameter(64).Online()
demo.single.View("Skyler").Size(64, 64)
```

## 尺寸与回退

三种尺寸覆盖列表、行内和页头；应用有图片时用图片替代首字母。

```go
demo.small.Reset().Initials("L").Name("Lin").Diameter(24).Online()
demo.standard.Reset().Initials("SK").Name("Skyler").Tint(theme.Primary).Diameter(32).Busy()
demo.large.Reset().Name("Guest").Diameter(40).Offline()
demo.photo.Reset().Image(photo).Name("Photo").Diameter(40)
```

## 头像组

`Group` 以固定间距重叠成员，列表比可见位置更长时用计数收尾。

```go
group.Reset().Diameter(40).Overlap(8)
group.Add().Initials("AD").Name("Ada").Tint(theme.Primary).Online()
group.Add().Initials("BO").Name("Bo").Tint(theme.Success)
group.AddCount("+8")
group.View("协作者")
```
