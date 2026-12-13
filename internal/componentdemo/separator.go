package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var separatorComponent = Component{
	ID: "separator", Title: "Separator", Category: "Layout", Summary: "水平和垂直内容分组分隔线。",
	paint: (*State).paintSeparator,
	Examples: []Example{
		{ID: "horizontal", Title: "水平分组", Description: "在设置行之间绘制一像素生产分隔线。", Snippet: `rows := [...]string{"Profile", "Notifications", "Appearance"}
for index, label := range rows {
    ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
    if index < len(rows)-1 {
        ui.Divider()
    }
}`, PageSnippet: `rows := [...]string{"Profile", "Notifications", "Appearance"}
for index, label := range rows {
    ui.Text(label)
    if index < len(rows)-1 {
        ui.Divider()
    }
}`, PageSnippetZh: `rows := [...]string{"Profile", "Notifications", "Appearance"}
for index, label := range rows {
    ui.Text(label)
    if index < len(rows)-1 {
        ui.Divider()
    }
}`},
		{ID: "vertical", Title: "垂直分组", Description: "在紧凑指标之间使用垂直分隔线。", Snippet: `labels := [...]string{"12 projects", "4 members", "99.9% uptime"}
ui.Row().Height(96).Background(theme.Card).Border(1, theme.Border).
    Radius(theme.Metrics.RadiusSurface).Children(func() {
        for index, label := range labels {
            ui.Column().Grow(1).Basis(0).Center().Children(func() {
                ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
            })
            if index < len(labels)-1 {
                ui.Divider().MarginY(20)
            }
        }
    })`, PageSnippet: `labels := [...]string{"12 projects", "4 members", "99.9% uptime"}
ui.Row().Height(96).Children(func() {
    for index, label := range labels {
        ui.Column().Grow(1).Basis(0).Center().Children(func() {
            ui.Text(label)
        })
        if index < len(labels)-1 {
            ui.Divider().MarginY(20)
        }
    }
})`, PageSnippetZh: `labels := [...]string{"12 projects", "4 members", "99.9% uptime"}
ui.Row().Height(96).Children(func() {
    for index, label := range labels {
        ui.Column().Grow(1).Basis(0).Center().Children(func() {
            ui.Text(label)
        })
        if index < len(labels)-1 {
            ui.Divider().MarginY(20)
        }
    }
})`},
		{ID: "overview", Title: "总览", Description: "水平与垂直分隔线在一个窗口里。", Height: 295},
	},
}

func (state *State) paintSeparator(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintSeparatorOverview(canvas, theme, size)
		return
	}
	state.drawPage(canvas, theme, size, 560, "Workspace settings", func() {
		if state.exampleID == "vertical" {
			labels := [...]string{"12 projects", "4 members", "99.9% uptime"}
			ui.Row().Height(96).Background(theme.Card).Border(1, theme.Border).Radius(theme.Metrics.RadiusSurface).Children(func() {
				for index, label := range labels {
					ui.Column().Grow(1).Basis(0).Center().Children(func() {
						ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
					})
					if index < len(labels)-1 {
						ui.Divider().MarginY(20)
					}
				}
			})
		} else {
			rows := [...]string{"Profile", "Notifications", "Appearance"}
			for index, label := range rows {
				ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
				if index < len(rows)-1 {
					ui.Divider()
				}
			}
		}
		caption(state.Text("仅绘制结构边界。", "Draws structural boundaries only."))
	})
}

// paintSeparatorOverview draws the horizontal settings rows and the vertical
// metric strip in one window.
func (state *State) paintSeparatorOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	section := func(title string) {
		ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
	}
	state.drawPage(canvas, theme, size, 560, "Workspace settings", func() {
		section(state.Text("水平分组", "Horizontal"))
		rows := [...]string{state.Text("个人资料", "Profile"), state.Text("通知", "Notifications"), state.Text("外观", "Appearance")}
		for index, label := range rows {
			ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
			if index < len(rows)-1 {
				ui.Divider()
			}
		}

		section(state.Text("垂直分组", "Vertical"))
		labels := [...]string{state.Text("12 个项目", "12 projects"), state.Text("4 位成员", "4 members"), state.Text("99.9% 可用性", "99.9% uptime")}
		ui.Row().Height(96).Background(theme.Card).Border(1, theme.Border).Radius(theme.Metrics.RadiusSurface).Children(func() {
			for index, label := range labels {
				ui.Column().Grow(1).Basis(0).Center().Children(func() {
					ui.Text(label).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium)
				})
				if index < len(labels)-1 {
					ui.Divider().MarginY(20)
				}
			}
		})
	})
}
