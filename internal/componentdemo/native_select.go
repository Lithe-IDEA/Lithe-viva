package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var nativeSelectComponent = Component{
	ID: "native-select", Title: "Native Select", Category: "Forms", Summary: "由操作系统拥有弹窗生命周期的选择触发器。",
	paint: (*State).paintNativeSelect,
	Examples: []Example{
		{ID: "default", Title: "系统选择器", Description: "点击触发器切换受控 open 快照。", Snippet: `components.PaintNativeSelect(canvas, theme, bounds, components.NativeSelectSnapshot{
    ID: tree.ID(page, "environment"), Label: "Environment",
    Value: "production", Display: "Production", Hint: "Choose environment",
    Open: open,
})
if canvas.Clicked(tree.ID(page, "environment")) {
    open = !open
}`, PageSnippet: `environment := "Production"
ui.Select(&environment, []string{"Development", "Staging", "Production"}, nil).
    Label("Environment").Hint("Choose environment")`, PageSnippetZh: `environment := "Production"
ui.Select(&environment, []string{"Development", "Staging", "Production"}, nil).
    Label("Environment").Hint("Choose environment")`},
		{ID: "states", Title: "选择器状态", Description: "紧凑、无效与禁用触发器。", Snippet: `regions := []string{"us-east", "eu-west", "ap-south"}
teams := []string{"No team"}
plans := []string{"Enterprise"}
ui.Select(&region, regions, nil).
    Label("Region").Placeholder("Select a region").Small()
ui.Select(&team, teams, nil).
    Label("Team").Placeholder("No team").Invalid(team == "")
plan := "Enterprise"
ui.Select(&plan, plans, nil).Label("Plan").Disabled(true)`, PageSnippet: `regions := []string{"us-east", "eu-west", "ap-south"}
teams := []string{"No team"}
plans := []string{"Enterprise"}
ui.Select(&m.region, regions, nil).
    Label("Region").Placeholder("Select a region").Small()
ui.Select(&m.team, teams, nil).
    Label("Team").Placeholder("No team").Invalid(m.team == "")
m.plan = "Enterprise"
ui.Select(&m.plan, plans, nil).Label("Plan").Disabled(true)`, PageSnippetZh: `regions := []string{"us-east", "eu-west", "ap-south"}
teams := []string{"No team"}
plans := []string{"Enterprise"}
ui.Select(&m.region, regions, nil).
    Label("Region").Placeholder("Select a region").Small()
ui.Select(&m.team, teams, nil).
    Label("Team").Placeholder("No team").Invalid(m.team == "")
m.plan = "Enterprise"
ui.Select(&m.plan, plans, nil).Label("Plan").Disabled(true)`},
		{ID: "overview", Title: "总览", Description: "系统选择器与紧凑、无效、禁用状态在一个窗口里。", Height: 620},
	},
}

// nativeSelectDemo is the caller-owned value of the page-first Select.
type nativeSelectDemo struct {
	environment string
	ready       bool
}

// nativeSelectStatesDemo is the caller-owned value of each trigger in the states
// example. The team Select stays invalid until a value is chosen.
type nativeSelectStatesDemo struct {
	region, team, plan string
	ready              bool
}

func (state *State) paintNativeSelect(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	environments := []string{"Development", "Staging", "Production"}
	if state.exampleID == "overview" {
		state.paintNativeSelectOverview(canvas, theme, size, environments)
		return
	}
	if state.exampleID == "default" {
		state.drawPage(canvas, theme, size, 560, state.Text("Native Select · 系统弹窗", "Native Select · System popup"), func() {
			demo := ui.State[nativeSelectDemo]("native-select-demo")
			if !demo.ready {
				demo.ready, demo.environment = true, "Production"
			}
			ui.Select(&demo.environment, environments, nil).
				Label("Environment").Hint("Choose environment").FillWidth()
			state.values[0] = nativeSelectValueIndex(demo.environment)
			ui.Text(state.Text("平台适配器负责系统弹窗。", "The platform adapter owns the system popup.")).FontSize(theme.Metrics.FontSizeS).Muted()
		})
		return
	}

	regions := []string{"us-east", "eu-west", "ap-south"}
	teams := []string{"No team"}
	plans := []string{"Enterprise"}
	state.drawPage(canvas, theme, size, 560, state.Text("Native Select · 系统弹窗", "Native Select · System popup"), func() {
		demo := ui.State[nativeSelectStatesDemo]("native-select-states")
		if !demo.ready {
			demo.ready, demo.plan = true, "Enterprise"
		}
		ui.Select(&demo.region, regions, nil).
			Label("Region").Placeholder("Select a region").Small().FillWidth()
		ui.Select(&demo.team, teams, nil).
			Label("Team").Placeholder("No team").Invalid(demo.team == "").FillWidth()
		ui.Select(&demo.plan, plans, nil).Label("Plan").Disabled(true).FillWidth()
	})
}

func nativeSelectValueIndex(value string) int32 {
	switch value {
	case "Development":
		return 1
	case "Staging":
		return 2
	case "Production":
		return 3
	default:
		return 0
	}
}

// paintNativeSelectOverview draws the environment select and the compact,
// invalid and disabled triggers in one window.
func (state *State) paintNativeSelectOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size, environments []string) {
	regions := []string{"us-east", "eu-west", "ap-south"}
	teams := []string{"No team"}
	plans := []string{"Enterprise"}
	section := func(title string) {
		ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
	}
	state.drawPage(canvas, theme, size, 560, state.Text("Native Select · 系统弹窗", "Native Select · System popup"), func() {
		section(state.Text("系统选择器", "System popup"))
		demo := ui.State[nativeSelectDemo]("native-select-overview")
		if !demo.ready {
			demo.ready, demo.environment = true, "Production"
		}
		ui.Select(&demo.environment, environments, nil).
			Label("Environment").Hint("Choose environment").FillWidth()

		section(state.Text("状态", "States"))
		states := ui.State[nativeSelectStatesDemo]("native-select-overview-states")
		if !states.ready {
			states.ready, states.plan = true, "Enterprise"
		}
		ui.Select(&states.region, regions, nil).
			Label("Region").Placeholder("Select a region").Small().FillWidth()
		ui.Select(&states.team, teams, nil).
			Label("Team").Placeholder("No team").Invalid(states.team == "").FillWidth()
		ui.Select(&states.plan, plans, nil).Label("Plan").Disabled(true).FillWidth()
	})
}
