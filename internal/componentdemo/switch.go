package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var switchComponent = Component{
	ID: "switch", Title: "Switch", Category: "Forms", Summary: "受控开关与有界的状态过渡。",
	paint: (*State).paintSwitch,
	Examples: []Example{
		{ID: "default", Title: "受控开关", Description: "点击改变目标状态，生产组件使用运行器的帧时钟过渡。", Snippet: `ui.Row().Gap(12).Items(ui.Center).Children(func() {
    ui.Switch(&enabled, "").Hit(notifications, "Desktop notifications")
    ui.Text("Desktop notifications").FontSize(theme.Metrics.FontSizeM)
})`, PageSnippet: `enabled := false
ui.Switch(&enabled, "Desktop notifications")`, PageSnippetZh: `enabled := false
ui.Switch(&enabled, "桌面通知")`},
		{ID: "sizes", Title: "两种尺寸", Description: "默认与紧凑开关独立受控。", Snippet: `ui.Row().Gap(12).Children(func() {
    ui.Switch(&normal, "").Hit(defaultID, "Default size")
    ui.Switch(&compact, "").Hit(smallID, "Compact size").Small()
})`, PageSnippet: `normal, compact := false, false
ui.Row().Gap(12).Children(func() {
    ui.Switch(&normal, "Default size")
    ui.Switch(&compact, "Compact size").Small()
})`, PageSnippetZh: `normal, compact := false, false
ui.Row().Gap(12).Children(func() {
    ui.Switch(&normal, "默认尺寸")
    ui.Switch(&compact, "紧凑尺寸").Small()
})`},
		{ID: "states", Title: "启用与禁用", Description: "一个可切换开关和开、关两种禁用状态。", Snippet: `ui.Switch(&notify, "").Hit(notifyID, "Desktop notifications")
ui.Switch(&off, "").Hit(offID, "Disabled · Off").Disabled(true)
ui.Switch(&on, "").Hit(onID, "Disabled · On").Disabled(true)`, PageSnippet: `notifications, off, on := false, false, true
ui.Switch(&notifications, "Desktop notifications")
ui.Switch(&off, "Disabled · Off").Disabled(true)
ui.Switch(&on, "Disabled · On").Disabled(true)`, PageSnippetZh: `notifications, off, on := false, false, true
ui.Switch(&notifications, "桌面通知")
ui.Switch(&off, "禁用 · 关闭").Disabled(true)
ui.Switch(&on, "禁用 · 开启").Disabled(true)`},
		{ID: "types", Title: "形状、文字与图标", Description: "圆形（默认）、圆角方形和线形三种外观；轨道里可放文字，滑块里可放图标；", Snippet: `ui.Switch(&m.round, "Round").SwitchType(ui.SwitchTypeRound)
ui.Switch(&m.line, "Line").SwitchType(ui.SwitchTypeLine)
ui.Switch(&m.text, "Text").SwitchText("ON", "OFF")
ui.Switch(&m.icons, "Icons").SwitchIcons(m.checkIcon, m.crossIcon)`, PageSnippet: `ui.Switch(&m.round, "Round").SwitchType(ui.SwitchTypeRound)
ui.Switch(&m.line, "Line").SwitchType(ui.SwitchTypeLine)
ui.Switch(&m.text, "Text").SwitchText("ON", "OFF")
ui.Switch(&m.icons, "Icons").SwitchIcons(m.checkIcon, m.crossIcon)`, PageSnippetZh: `ui.Switch(&m.round, "Round").SwitchType(ui.SwitchTypeRound)
ui.Switch(&m.line, "Line").SwitchType(ui.SwitchTypeLine)
ui.Switch(&m.text, "Text").SwitchText("ON", "OFF")
ui.Switch(&m.icons, "Icons").SwitchIcons(m.checkIcon, m.crossIcon)`},
		{ID: "overview", Title: "总览", Description: "受控开关、尺寸、状态与三种形状在一个窗口里。", Height: 474},
	},
}

var (
	switchUI = tree.Feature("switch")
	// switchToggle's item i is the i-th switch of the example.
	switchToggle = tree.Sub(switchUI, tree.Name("toggle"))
)

type switchState struct {
	checked uint16
	// toggles are the values a Page Switch binds, one per example row: a stable
	// address keeps the page's bound names from allocating in every paint.
	toggles [16]bool
}

// switchSamples are the switches of the shapes example: each is one row.
var switchSamples = [...]struct {
	round, line, small bool
	text               [2]string
	icons              bool
	label              [2]string
}{
	{label: [2]string{"圆形", "Circle"}},
	{round: true, label: [2]string{"圆角方形", "Round"}},
	{line: true, label: [2]string{"线形", "Line"}},
	{text: [2]string{"ON", "OFF"}, label: [2]string{"轨道文字", "Text"}},
	{icons: true, label: [2]string{"滑块图标", "Icons"}},
	{icons: true, line: true, label: [2]string{"线形加图标", "Line with icons"}},
	{small: true, label: [2]string{"小尺寸", "Small"}},
}

func (state *State) paintSwitchShapes(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	state.drawPage(canvas, theme, size, 640, state.Text("Switch · 形状", "Switch · Shapes"), func() {
		// Two columns of four, so every sample fits the example's card.
		ui.Row().Gap(32).Children(func() {
			for column := range 2 {
				ui.Column().Gap(10).Children(func() {
					for index := column * 4; index < min(column*4+4, len(switchSamples)); index++ {
						state.paintSwitchSample(theme, index)
					}
				})
			}
		})
	})
}

func (state *State) paintSwitchSample(theme gfx.Theme, index int) {
	state.paintSwitchSampleAt(theme, index, index)
}

// paintSwitchSampleAt paints one shapes-example switch into a caller-chosen
// slot, so the overview can keep its sections' state apart.
func (state *State) paintSwitchSampleAt(theme gfx.Theme, sampleIndex, slot int) {
	sample := switchSamples[sampleIndex]
	checked := state.switches.checked&(1<<slot) != 0
	ui.Row().Gap(12).Items(ui.Center).PadX(12).Children(func() {
		state.switches.toggles[slot] = checked
		control := ui.Switch(&state.switches.toggles[slot], "").Hit(switchToggle.At(slot), state.Text(sample.label[0], sample.label[1]))
		switch {
		case sample.round:
			control = control.SwitchType(ui.SwitchTypeRound)
		case sample.line:
			control = control.SwitchType(ui.SwitchTypeLine)
		}
		if sample.text[0] != "" {
			control = control.SwitchText(sample.text[0], sample.text[1])
		}
		if sample.icons {
			control = control.SwitchIcons(switchCheckIcon, switchCrossIcon)
		}
		if sample.small {
			control = control.Small()
		}
		if control.Clicked() {
			state.switches.checked ^= 1 << slot
		}
		ui.Text(state.Text(sample.label[0], sample.label[1])).FontSize(theme.Metrics.FontSizeM)
	})
}

// The marks a switch's thumb carries in the shapes example.
var (
	switchCheckIcon = gfx.Icon{ViewBox: 24, Stroke: 3, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
		gfx.MoveTo(4.5, 12.5), gfx.LineTo(9.5, 17.5), gfx.LineTo(19.5, 6.5),
	}}
	switchCrossIcon = gfx.Icon{ViewBox: 24, Stroke: 3, Cap: gfx.CapRound, Join: gfx.JoinRound, Commands: []gfx.PathCommand{
		gfx.MoveTo(6, 6), gfx.LineTo(18, 18), gfx.MoveTo(18, 6), gfx.LineTo(6, 18),
	}}
)

func (state *State) paintSwitch(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintSwitchOverview(canvas, theme, size)
		return
	}
	if state.exampleID == "types" {
		state.paintSwitchShapes(canvas, theme, size)
		return
	}
	labels := []string{state.Text("桌面通知", "Desktop notifications")}
	switch state.exampleID {
	case "sizes":
		labels = []string{state.Text("默认尺寸", "Default size"), state.Text("紧凑尺寸", "Compact size")}
	case "states":
		labels = []string{
			state.Text("桌面通知", "Desktop notifications"),
			state.Text("禁用 · 关闭", "Disabled · Off"),
			state.Text("禁用 · 开启", "Disabled · On"),
		}
	}
	state.drawPage(canvas, theme, size, 480, state.Text("Switch · 调用方持有状态", "Switch · Caller-owned state"), func() {
		for index, label := range labels {
			checked := state.switches.checked&(1<<index) != 0
			disabled := state.exampleID == "states" && index > 0
			if disabled {
				checked = index == 2
			}
			ui.Row().Gap(12).Items(ui.Center).PadX(12).MarginY(4).Children(func() {
				state.switches.toggles[index] = checked
				control := ui.Switch(&state.switches.toggles[index], "").Hit(switchToggle.At(index), label).Disabled(disabled)
				if state.exampleID == "sizes" && index == 1 {
					control.Small()
				}
				if control.Clicked() {
					state.switches.checked ^= 1 << index
				}
				color := theme.Foreground
				if disabled {
					color.Alpha *= 0.50
				}
				ui.Text(label).FontSize(theme.Metrics.FontSizeM).Color(color)
			})
		}
		caption := state.Text("首项状态：关闭", "First switch: off")
		if state.switches.checked&1 != 0 {
			caption = state.Text("首项状态：开启", "First switch: on")
		}
		ui.Text(caption).FontSize(theme.Metrics.FontSizeS).Muted()
	})
}

// paintSwitchOverview draws every Switch section in one window: the controlled
// switch, the two sizes, the enabled and disabled states, and the shapes.
func (state *State) paintSwitchOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	section := func(title string) {
		ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
	}
	state.drawPage(canvas, theme, size, 560, state.Text("Switch · 调用方持有状态", "Switch · Caller-owned state"), func() {
		section(state.Text("受控开关", "Controlled"))
		label := state.Text("桌面通知", "Desktop notifications")
		ui.Row().Gap(12).Items(ui.Center).Children(func() {
			state.switches.toggles[0] = state.switches.checked&1 != 0
			if ui.Switch(&state.switches.toggles[0], "").Hit(switchToggle.At(0), label).Clicked() {
				state.switches.checked ^= 1
			}
			ui.Text(label).FontSize(theme.Metrics.FontSizeM)
		})

		section(state.Text("两种尺寸", "Sizes"))
		ui.Row().Gap(24).Items(ui.Center).Children(func() {
			for index, label := range [2]string{state.Text("默认尺寸", "Default size"), state.Text("紧凑尺寸", "Compact size")} {
				slot := 1 + index
				state.switches.toggles[slot] = state.switches.checked&(1<<slot) != 0
				control := ui.Switch(&state.switches.toggles[slot], "").Hit(switchToggle.At(slot), label)
				if index == 1 {
					control.Small()
				}
				if control.Clicked() {
					state.switches.checked ^= 1 << slot
				}
				ui.Text(label).FontSize(theme.Metrics.FontSizeM)
			}
		})

		section(state.Text("启用与禁用", "Enabled and disabled"))
		ui.Row().Gap(24).Items(ui.Center).Children(func() {
			states := [3]struct {
				label    string
				disabled bool
				on       bool
			}{
				{state.Text("桌面通知", "Desktop notifications"), false, false},
				{state.Text("禁用 · 关闭", "Disabled · Off"), true, false},
				{state.Text("禁用 · 开启", "Disabled · On"), true, true},
			}
			for index, row := range states {
				slot := 3 + index
				on := row.on
				if !row.disabled {
					on = state.switches.checked&(1<<slot) != 0
				}
				state.switches.toggles[slot] = on
				control := ui.Switch(&state.switches.toggles[slot], "").Hit(switchToggle.At(slot), row.label).Disabled(row.disabled)
				if control.Clicked() && !row.disabled {
					state.switches.checked ^= 1 << slot
				}
				ui.Text(row.label).FontSize(theme.Metrics.FontSizeM)
			}
		})

		section(state.Text("形状、文字与图标", "Shapes, text and icons"))
		ui.Row().Gap(32).Children(func() {
			for column := range 2 {
				ui.Column().Gap(10).Children(func() {
					for index := column * 4; index < min(column*4+4, len(switchSamples)); index++ {
						state.paintSwitchSampleAt(theme, index, 6+index)
					}
				})
			}
		})
	})
}
