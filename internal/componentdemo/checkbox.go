package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var checkboxComponent = Component{
	ID: "checkbox", Title: "Checkbox", Category: "Forms", Summary: "由调用方保存选择的复选框。",
	paint: (*State).paintCheckbox,
	Examples: []Example{
		{ID: "default", Title: "接受条款", Description: "点击切换勾选；语义状态与可见反馈同步。", Snippet: `ui.Row().Gap(12).Items(ui.Center).Children(func() {
    ui.Checkbox(&accepted, "").Hit(terms, "Accept terms of use")
    ui.Text("Accept terms of use").FontSize(theme.Metrics.FontSizeM)
})`, PageSnippet: `ui.Checkbox(&m.accepted, "Accept terms of use")`, PageSnippetZh: `ui.Checkbox(&m.accepted, "接受使用条款")`},
		{ID: "selection", Title: "多项选择", Description: "三项桌面偏好独立选择，不模拟生产 API 尚未提供的混合态。", Snippet: `boxes := tree.Sub(page, tree.Name("box"))
for index, label := range [...]string{"Show line numbers", "Format on save", "Restore last window"} {
    checked := selected&(1<<index) != 0
    ui.Row().Gap(12).Items(ui.Center).Children(func() {
        if ui.Checkbox(&checked, "").Hit(boxes.At(index), label).Clicked() {
            selected ^= 1 << index
        }
        ui.Text(label).FontSize(theme.Metrics.FontSizeM)
    })
}`, PageSnippet: `labels := [...]string{"Show line numbers", "Format on save", "Restore last window"}
for index := range labels {
    ui.Checkbox(&m.preferences[index], labels[index])
}`, PageSnippetZh: `labels := [...]string{"显示行号", "保存时格式化", "恢复上次窗口"}
for index := range labels {
    ui.Checkbox(&m.preferences[index], labels[index])
}`},
		{ID: "states", Title: "校验与禁用", Description: "必选项未选时显示校验状态，另有两个禁用样本。", Snippet: `required := false
off, on := false, true
ui.Checkbox(&required, "Required: accept terms of use").Invalid(!required)
ui.Checkbox(&off, "Disabled · Unchecked").Disabled(true)
ui.Checkbox(&on, "Disabled · Checked").Disabled(true)`, PageSnippet: `m.required = false
m.on = true
ui.Checkbox(&m.required, "Required: accept terms of use").Invalid(!m.required)
ui.Checkbox(&m.off, "Disabled · Unchecked").Disabled(true)
ui.Checkbox(&m.on, "Disabled · Checked").Disabled(true)`, PageSnippetZh: `m.required = false
m.on = true
ui.Checkbox(&m.required, "必选：接受使用条款").Invalid(!m.required)
ui.Checkbox(&m.off, "禁用 · 未选择").Disabled(true)
ui.Checkbox(&m.on, "禁用 · 已选择").Disabled(true)`},
		{ID: "overview", Title: "总览", Description: "单项、多项与校验禁用状态在一个窗口里。", Height: 375},
	},
}

var (
	checkboxUI = tree.Feature("checkbox")
	// checkboxBox's item i is the i-th checkbox of the example.
	checkboxBox = tree.Sub(checkboxUI, tree.Name("box"))
)

type checkboxState struct {
	selected uint8
	// boxes are the values a Page Checkbox binds, one per example row: a stable
	// address keeps the page's bound names from allocating in every paint.
	// Seven slots: the single, multiple and validation sections of the
	// overview each keep their own boxes.
	boxes [7]bool
}

func (state *State) paintCheckbox(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintCheckboxOverview(canvas, theme, size)
		return
	}
	if state.exampleID == "states" {
		state.paintCheckboxStates(canvas, theme, size)
		return
	}
	labels := []string{state.Text("接受使用条款", "Accept terms of use")}
	if state.exampleID == "selection" {
		labels = []string{
			state.Text("显示行号", "Show line numbers"),
			state.Text("保存时格式化", "Format on save"),
			state.Text("恢复上次窗口", "Restore last window"),
		}
	}
	caption := state.Text("点击方框，或用 Tab / Space 切换。", "Click the box, or press Tab / Space to toggle.")
	if state.exampleID == "default" && state.checkbox.boxes[0] {
		caption = state.Text("已接受使用条款。", "Terms accepted.")
	}
	state.drawPage(canvas, theme, size, 480, state.Text("Checkbox · 显式选择", "Checkbox · Explicit selection"), func() {
		for index, label := range labels {
			ui.Row().Gap(12).Items(ui.Center).Children(func() {
				ui.Checkbox(&state.checkbox.boxes[index], "").Hit(checkboxBox.At(index), label)
				ui.Text(label).FontSize(theme.Metrics.FontSizeM)
			})
		}
		ui.Text(caption).FontSize(theme.Metrics.FontSizeS).Muted()
	})
}

// paintCheckboxStates keeps the validation example on the page API: the required
// box is invalid while it is unchecked, and the two fixed rows stay disabled.
func (state *State) paintCheckboxStates(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	labels := []string{
		state.Text("必选：接受使用条款", "Required: accept terms of use"),
		state.Text("禁用 · 未选择", "Disabled · Unchecked"),
		state.Text("禁用 · 已选择", "Disabled · Checked"),
	}
	state.drawPage(canvas, theme, size, 480, state.Text("Checkbox · 显式选择", "Checkbox · Explicit selection"), func() {
		for index, label := range labels {
			checked := state.checkbox.selected&(1<<index) != 0
			disabled := index > 0
			if disabled {
				checked = index == 2
			}
			ui.Row().Gap(12).Items(ui.Center).PadX(12).MarginY(2).Children(func() {
				state.checkbox.boxes[index] = checked
				if ui.Checkbox(&state.checkbox.boxes[index], "").
					Hit(checkboxBox.At(index), label).
					Invalid(index == 0 && !checked).
					Disabled(disabled).Clicked() {
					state.checkbox.selected ^= 1 << index
				}
				color := theme.Foreground
				if disabled {
					color.Alpha *= 0.50
				}
				ui.Text(label).FontSize(theme.Metrics.FontSizeM).Color(color)
			})
		}
		ui.Text(state.Text("点击方框，或用 Tab / Space 切换。", "Click the box, or press Tab / Space to toggle.")).
			FontSize(theme.Metrics.FontSizeS).Muted()
	})
}

// paintCheckboxOverview draws every Checkbox section in one window: one box,
// three independent preferences, and the validation rows.
func (state *State) paintCheckboxOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	section := func(title string) {
		ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
	}
	state.drawPage(canvas, theme, size, 480, state.Text("Checkbox · 显式选择", "Checkbox · Explicit selection"), func() {
		section(state.Text("单项", "Single"))
		label := state.Text("接受使用条款", "Accept terms of use")
		ui.Row().Gap(12).Items(ui.Center).Children(func() {
			if ui.Checkbox(&state.checkbox.boxes[0], "").Hit(checkboxBox.At(0), label).Clicked() {
				state.checkbox.selected ^= 1 << 0
			}
			ui.Text(label).FontSize(theme.Metrics.FontSizeM)
		})

		section(state.Text("多项", "Multiple"))
		preferences := [3]string{
			state.Text("显示行号", "Show line numbers"),
			state.Text("保存时格式化", "Format on save"),
			state.Text("恢复上次窗口", "Restore last window"),
		}
		for index, preference := range preferences {
			slot := 1 + index
			ui.Row().Gap(12).Items(ui.Center).Children(func() {
				if ui.Checkbox(&state.checkbox.boxes[slot], "").Hit(checkboxBox.At(slot), preference).Clicked() {
					state.checkbox.selected ^= 1 << slot
				}
				ui.Text(preference).FontSize(theme.Metrics.FontSizeM)
			})
		}

		section(state.Text("校验与禁用", "Validation and disabled"))
		required := state.Text("必选：接受使用条款", "Required: accept terms of use")
		ui.Row().Gap(12).Items(ui.Center).Children(func() {
			if ui.Checkbox(&state.checkbox.boxes[4], "").Hit(checkboxBox.At(4), required).
				Invalid(!state.checkbox.boxes[4]).Clicked() {
				state.checkbox.selected ^= 1 << 4
			}
			ui.Text(required).FontSize(theme.Metrics.FontSizeM)
		})
		disabledLabels := [2]string{state.Text("禁用 · 未选择", "Disabled · Unchecked"), state.Text("禁用 · 已选择", "Disabled · Checked")}
		for index, label := range disabledLabels {
			slot := 5 + index
			state.checkbox.boxes[slot] = index == 1
			ui.Row().Gap(12).Items(ui.Center).Children(func() {
				ui.Checkbox(&state.checkbox.boxes[slot], "").Hit(checkboxBox.At(slot), label).Disabled(true)
				ui.Text(label).FontSize(theme.Metrics.FontSizeM).Color(theme.Foreground.WithAlpha(0.5))
			})
		}
	})
}
