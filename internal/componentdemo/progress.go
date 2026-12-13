package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var progressComponent = Component{
	ID: "progress", Title: "Progress", Category: "Feedback", Summary: "确定型进度条及边界值夹取。",
	paint: (*State).paintProgress,
	Examples: []Example{
		{ID: "default", Title: "上传进度", Description: "生产进度条展示一个调用方提供的确定值。", Snippet: `ui.Column().Gap(8).Children(func() {
    ui.Text("Uploading assets · 64%").FontSize(ui.PageTheme().Metrics.FontSizeM)
    ui.Progress(0.64)
})`, PageSnippet: `ui.Column().Gap(8).Children(func() {
    ui.Text("Uploading assets · 64%")
    ui.Progress(0.64)
})`, PageSnippetZh: `ui.Column().Gap(8).Children(func() {
    ui.Text("Uploading assets · 64%")
    ui.Progress(0.64)
})`},
		{ID: "states", Title: "进度状态", Description: "同时展示空、进行中与完成状态。", Snippet: `labels := [...]string{"Queued", "Compiling", "Complete"}
values := [...]float32{0, 0.42, 1}
for index, label := range labels {
    ui.Column().Gap(8).Children(func() {
        ui.Text(label).FontSize(ui.PageTheme().Metrics.FontSizeM)
        ui.Progress(values[index])
    })
}`, PageSnippet: `labels := [...]string{"Queued", "Compiling", "Complete"}
values := [...]float32{0, 0.42, 1}
for index, label := range labels {
    ui.Column().Gap(8).Children(func() {
        ui.Text(label)
        ui.Progress(values[index])
    })
}`, PageSnippetZh: `labels := [...]string{"Queued", "Compiling", "Complete"}
values := [...]float32{0, 0.42, 1}
for index, label := range labels {
    ui.Column().Gap(8).Children(func() {
        ui.Text(label)
        ui.Progress(values[index])
    })
}`},
		{ID: "overview", Title: "总览", Description: "确定进度与空/进行中/完成状态在一个窗口里。", Height: 250},
	},
}

func (state *State) paintProgress(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintProgressOverview(canvas, theme, size)
		return
	}
	state.drawPage(canvas, theme, size, 520, "Deployment", func() {
		if state.exampleID == "default" {
			ui.Text("Uploading assets · 64%").FontSize(theme.Metrics.FontSizeM)
			ui.Progress(0.64)
			caption("Caller-owned normalized fraction.")
			return
		}
		labels := [...]string{"Queued", "Compiling", "Complete"}
		values := [...]float32{0, 0.42, 1}
		for index, label := range labels {
			ui.Column().Gap(8).Children(func() {
				ui.Text(label).FontSize(theme.Metrics.FontSizeM)
				ui.Progress(values[index])
			})
		}
	})
}

// paintProgressOverview draws the single bar and the three states in one window.
func (state *State) paintProgressOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	state.drawPage(canvas, theme, size, 520, "Deployment", func() {
		section := func(title string) {
			ui.Text(title).FontSize(theme.Metrics.FontSizeS).Weight(gfx.WeightSemibold).Muted()
		}
		section(state.Text("确定进度", "Determinate"))
		ui.Text(state.Text("正在上传资源 · 64%", "Uploading assets · 64%")).FontSize(theme.Metrics.FontSizeM)
		ui.Progress(0.64)
		caption(state.Text("比例由调用方提供并归一化。", "Caller-owned normalized fraction."))

		section(state.Text("进度状态", "States"))
		labels := [...]string{state.Text("排队中", "Queued"), state.Text("编译中", "Compiling"), state.Text("已完成", "Complete")}
		values := [...]float32{0, 0.42, 1}
		for index, label := range labels {
			ui.Column().Gap(8).Children(func() {
				ui.Text(label).FontSize(theme.Metrics.FontSizeM)
				ui.Progress(values[index])
			})
		}
	})
}
