---
title: 单选组
description: 由调用方保存的单选值，纵向或横向排列。
---

单选组恰好选中一个选项。值归调用方所有，组负责键盘和焦点，因此方向键在表单和设置页里的行为一致。

## 纵向

纵向组是表单的默认形态：一行一个选项，读者可以逐条比较。

```go
ui.RadioGroup().Children(func() {
    ui.Radio(&m.plan, "个人", "个人")
    ui.Radio(&m.plan, "团队", "团队")
    ui.Radio(&m.plan, "企业", "企业")
})
```

## 横向

`FocusGroup(ui.FocusHorizontal)` 把选项排成一行，方向键沿这一行移动。适合能放进筛选条的短列表。

```go
ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(func() {
    ui.Radio(&m.plan, "个人", "个人")
    ui.Radio(&m.plan, "团队", "团队")
    ui.Radio(&m.plan, "企业", "企业")
})
```

## 无效与禁用

页面级 `Radio` 逐控件标记校验，所以「某个选项无效」需要用 canvas 组：构建时传入选项的 `Invalid` 与 `Disabled`。

```go
options := [3]components.RadioOption{
    {ID: radioGroupItem.At(0), Label: "个人"},
    {ID: radioGroupItem.At(1), Label: "团队", Invalid: true},
    {ID: radioGroupItem.At(2), Label: "企业", Disabled: true},
}
group := components.BeginRadioGroup(canvas, theme, slot.Rect(), options[:], radioGroupItem.At(int(m.plan)))
group.Paint()
```
