package componentdemo

import (
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var radioGroupComponent = Component{
	ID: "radio-group", Title: "Radio Group", Category: "Forms", Summary: "调用方持有单选值的纵向与横向选项组。",
	paint: (*State).paintRadioGroup, key: (*State).keyRadioGroup, initialize: (*State).initializeRadioGroup,
	Examples: []Example{
		{ID: "vertical", Title: "纵向选择", Description: "点击方案切换单一选中值。", Snippet: `plan := tree.Sub(page, tree.Name("plan"))
options := []components.RadioOption{
    {ID: plan.At(0), Label: "Personal"},
    {ID: plan.At(1), Label: "Team"},
    {ID: plan.At(2), Label: "Enterprise"},
}
group := components.BeginRadioGroup(canvas, theme, bounds, options, selected)
if id, ok := group.Paint().Clicked(); ok {
    selected = id
}`, PageSnippet: `plan := "Team"
ui.RadioGroup().Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise")
})`, PageSnippetZh: `plan := "Team"
ui.RadioGroup().Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise")
})`},
		{ID: "horizontal", Title: "横向选择", Description: "等宽横向选项适合紧凑筛选。", Snippet: `plan := tree.Sub(page, tree.Name("plan"))
options := []components.RadioOption{
    {ID: plan.At(0), Label: "Personal"},
    {ID: plan.At(1), Label: "Team"},
    {ID: plan.At(2), Label: "Enterprise"},
}
group := components.BeginRadioGroup(canvas, theme, bounds, options, selected)
if id, ok := group.Horizontal().Paint().Clicked(); ok {
    selected = id
}`, PageSnippet: `plan := "Team"
ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise")
})`, PageSnippetZh: `plan := "Team"
ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise")
})`},
		{ID: "states", Title: "禁用与无效", Description: "展示选中、无效和局部禁用语义。", Snippet: `plan := tree.Sub(page, tree.Name("plan"))
options := []components.RadioOption{
    {ID: plan.At(0), Label: "Personal"},
    {ID: plan.At(1), Label: "Team", Invalid: true},
    {ID: plan.At(2), Label: "Enterprise", Disabled: true},
}
group := components.BeginRadioGroup(canvas, theme, bounds, options, selected)
if id, ok := group.Paint().Clicked(); ok {
    selected = id
}`, PageSnippet: `plan := "Team"
ui.RadioGroup().Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise").Disabled(true)
})`, PageSnippetZh: `plan := "Team"
ui.RadioGroup().Children(func() {
    ui.Radio(&plan, "Personal", "Personal")
    ui.Radio(&plan, "Team", "Team")
    ui.Radio(&plan, "Enterprise", "Enterprise").Disabled(true)
})`},
		{ID: "overview", Title: "总览", Description: "纵向、横向与校验禁用状态在一个窗口里。", Height: 281},
	},
}

var (
	radioGroupUI = tree.Feature("radio-group")
	// radioGroupItem's item i is the i-th plan.
	radioGroupItem = tree.Sub(radioGroupUI, tree.Name("plan"))
)

var radioGroupOptions = [...]components.RadioOption{
	{ID: radioGroupItem.At(0), Label: "Personal"},
	{ID: radioGroupItem.At(1), Label: "Team"},
	{ID: radioGroupItem.At(2), Label: "Enterprise"},
}

func (state *State) initializeRadioGroup() {
	state.values[0] = 1
}

// radioGroupOptionsFor returns the options with the example's invalid and disabled
// marks.
func (state *State) radioGroupOptionsFor() [len(radioGroupOptions)]components.RadioOption {
	options := radioGroupOptions
	if state.exampleID == "states" {
		options[1].Invalid = true
		options[2].Disabled = true
	}
	return options
}

func (state *State) keyRadioGroup(event gfx.KeyEvent) gfx.EventResult {
	if listIndex(event.Target, radioGroupItem) < 0 {
		return gfx.EventResult{}
	}
	options := state.radioGroupOptionsFor()
	next, handled := components.RadioGroupKeyDown(event.Target, options[:], components.DirectionLTR, event.Key)
	if !handled {
		return gfx.EventResult{}
	}
	nextValue := int32(listIndex(next, radioGroupItem))
	changed := state.values[0] != nextValue
	state.values[0] = nextValue
	return gfx.EventResult{Focus: next, FocusVisible: true, Handled: true, Repaint: changed}
}

// radioPageState is the page RadioGroup's model: the chosen plan, and whether
// the demo has seeded it from State.values.
type radioPageState struct {
	plan string
	init bool
}

func (state *State) paintRadioGroup(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintRadioGroupOverview(canvas, theme, size)
		return
	}
	if state.exampleID == "states" {
		state.paintRadioGroupStates(canvas, theme, size)
		return
	}
	horizontal := state.exampleID == "horizontal" && min(size.Width-48, float32(520)) >= 360
	plans := [...]string{"Personal", "Team", "Enterprise"}
	state.drawPage(canvas, theme, size, 520, "Workspace plan", func() {
		page := ui.State[radioPageState]("plan")
		if !page.init {
			page.plan, page.init = plans[state.values[0]], true
		}
		radios := func() {
			for index, plan := range plans {
				ui.Radio(&page.plan, plan, plan, ui.WithID(radioGroupItem.At(index)))
			}
		}
		if horizontal {
			ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(radios)
		} else {
			ui.RadioGroup().Children(radios)
		}
		if index := radioPlanIndex(plans[:], page.plan); index >= 0 {
			state.values[0] = int32(index)
		}
		caption(state.Text("方向键移动焦点并更新调用方选中值。", "Arrow keys move focus and update the caller's selection."))
	})
}

func radioPlanIndex(plans []string, plan string) int {
	for index, option := range plans {
		if option == plan {
			return index
		}
	}
	return -1
}

// paintRadioGroupStates keeps the invalid example on the canvas API: the page
// Radio has no per-option invalid state.
func (state *State) paintRadioGroupStates(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	var slot ui.Box
	state.drawPage(canvas, theme, size, 520, "Workspace plan", func() {
		slot = ui.Slot().Height(theme.Metrics.ControlHeight*3 + 24)
		caption(state.Text("方向键移动焦点并更新调用方选中值。", "Arrow keys move focus and update the caller's selection."))
	})
	options := state.radioGroupOptionsFor()
	group := components.BeginRadioGroup(canvas, theme, slot.Rect(), options[:], radioGroupItem.At(int(state.values[0])))
	group.Paint()
	if index, ok := canvas.ClickedIn(radioGroupItem); ok {
		state.values[0] = int32(index)
	}
}

// radioOverviewState holds the overview's two page groups: the vertical plan and
// the horizontal plan, each with its own selection.
type radioOverviewState struct {
	vertical   string
	horizontal string
	init       bool
}

// paintRadioGroupOverview draws the vertical group, the horizontal group and the
// options with invalid and disabled marks in one window.
func (state *State) paintRadioGroupOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	plans := [...]string{"Personal", "Team", "Enterprise"}
	section := func(title string) {
		ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
	}
	state.drawPage(canvas, theme, size, 520, state.Text("Workspace plan", "Workspace plan"), func() {
		page := ui.State[radioOverviewState]("radio-overview")
		if !page.init {
			index := int(state.values[0])
			if index < 0 || index >= len(plans) {
				index = 1
			}
			page.vertical = plans[index]
			page.horizontal = plans[1]
			page.init = true
		}

		section(state.Text("纵向选择", "Vertical"))
		ui.RadioGroup().Children(func() {
			for index, plan := range plans {
				ui.Radio(&page.vertical, plan, plan, ui.WithID(radioGroupItem.At(index)))
			}
		})

		section(state.Text("横向选择", "Horizontal"))
		ui.Row().Gap(12).FocusGroup(ui.FocusHorizontal).Children(func() {
			for index, plan := range plans {
				ui.Radio(&page.horizontal, plan, plan, ui.WithID(radioGroupItem.At(3+index)))
			}
		})

		section(state.Text("禁用与无效", "Invalid and disabled"))
		slot := ui.Slot().Height(theme.Metrics.ControlHeight*3 + 24)
		options := [3]components.RadioOption{
			{ID: radioGroupItem.At(6), Label: plans[0]},
			{ID: radioGroupItem.At(7), Label: plans[1], Invalid: true},
			{ID: radioGroupItem.At(8), Label: plans[2], Disabled: true},
		}
		group := components.BeginRadioGroup(canvas, theme, slot.Rect(), options[:], radioGroupItem.At(6+int(state.values[0])))
		group.Paint()
		if index, ok := canvas.ClickedIn(radioGroupItem); ok && index >= 6 && index <= 8 {
			state.values[0] = int32(index - 6)
		}
		if index := radioPlanIndex(plans[:], page.vertical); index >= 0 {
			state.values[0] = int32(index)
		}
		caption(state.Text("方向键移动焦点并更新调用方选中值。", "Arrow keys move focus and update the caller's selection."))
	})
}
