package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// sonnerDemo is the page-owned toaster of one example, made once so a warm
// paint reuses the stack and its identities.
type sonnerDemo struct {
	toaster   ui.Toaster
	seeded    bool
	shownType int32
}

var sonnerComponent = Component{
	ID: "sonner", Title: "Sonner", Category: "Feedback", Summary: "调用方管理生命周期的通知堆栈。",
	paint: (*State).paintSonner, initialize: (*State).initializeSonner,
	Examples: []Example{
		{ID: "default", Title: "单条通知", Description: "真实 Toast 配方，带稳定操作与关闭 ID。", Snippet: `toast := tree.ID(page, "toast")
toasts := [...]components.SonnerToast{{
    Snapshot: components.ToastSnapshot{
        Title: "Project saved", Description: "All local changes are written.", Type: components.ToastSuccess,
    },
    Scope: toast, DismissID: tree.ID(page, "dismiss"),
    ActionID: tree.ID(page, "action"), ActionLabel: "View",
}}
components.PaintSonner(canvas, theme, viewport, toasts[:], components.SonnerOptions{Layer: 40})`, PageSnippet: `if !m.notified {
    m.toaster.ShowAction("Project saved", "All local changes are written.", ui.ToastSuccess, "View")
    m.notified = true
}
if ui.Button("Save project").Clicked() {
    m.toaster.ShowAction("Project saved", "All local changes are written.", ui.ToastSuccess, "View")
}
ui.Toasts(&m.toaster)`, PageSnippetZh: `if !m.notified {
    m.toaster.ShowAction("项目已保存", "所有本地更改均已写入。", ui.ToastSuccess, "查看")
    m.notified = true
}
if ui.Button("保存项目").Clicked() {
    m.toaster.ShowAction("项目已保存", "所有本地更改均已写入。", ui.ToastSuccess, "查看")
}
ui.Toasts(&m.toaster)`},
		{ID: "stack", Title: "折叠堆栈", Description: "最新通知在前，使用小间距叠放。", Snippet: `toast := tree.Sub(page, tree.Name("toast"))
toasts := [...]components.SonnerToast{
    {Snapshot: components.ToastSnapshot{Title: "Project saved", Type: components.ToastSuccess},
        Scope: toast.At(0)},
    {Snapshot: components.ToastSnapshot{Title: "Update available", Type: components.ToastInfo},
        Scope: toast.At(1)},
    {Snapshot: components.ToastSnapshot{Title: "Connection lost", Type: components.ToastError},
        Scope: toast.At(2)},
}
components.PaintSonner(canvas, theme, viewport, toasts[:], components.SonnerOptions{Layer: 40})`, PageSnippet: `if !m.notified {
    m.toaster.Show("Project saved", "All local changes are written.", ui.ToastSuccess)
    m.toaster.Show("Update available", "Takes effect after the app restarts.", ui.ToastInfo)
    m.toaster.Show("Connection lost", "Waiting for the network to recover.", ui.ToastError)
    m.notified = true
}
ui.Toasts(&m.toaster)`, PageSnippetZh: `if !m.notified {
    m.toaster.Show("项目已保存", "所有本地更改均已写入。", ui.ToastSuccess)
    m.toaster.Show("有可用更新", "重启应用后生效。", ui.ToastInfo)
    m.toaster.Show("连接已中断", "正在等待网络恢复。", ui.ToastError)
    m.notified = true
}
ui.Toasts(&m.toaster)`},
		{ID: "expanded", Title: "展开堆栈", Description: "显式展开多条不同语义通知。", Snippet: `toast := tree.Sub(page, tree.Name("toast"))
action := tree.Sub(page, tree.Name("action"))
toasts := [...]components.SonnerToast{
    {Snapshot: components.ToastSnapshot{Title: "Project saved", Type: components.ToastSuccess},
        Scope: toast.At(0), ActionID: action.At(0), ActionLabel: "View"},
    {Snapshot: components.ToastSnapshot{Title: "Update available", Type: components.ToastInfo},
        Scope: toast.At(1), ActionID: action.At(1), ActionLabel: "Later"},
    {Snapshot: components.ToastSnapshot{Title: "Connection lost", Type: components.ToastError},
        Scope: toast.At(2)},
}
components.PaintSonner(canvas, theme, viewport, toasts[:], components.SonnerOptions{
    Layer: 40, Expanded: true,
})`, PageSnippet: `m.toaster.Expanded = true
if !m.notified {
    m.toaster.ShowAction("Project saved", "All local changes are written.", ui.ToastSuccess, "View")
    m.toaster.ShowAction("Update available", "Takes effect after the app restarts.", ui.ToastInfo, "Later")
    m.toaster.Show("Connection lost", "Waiting for the network to recover.", ui.ToastError)
    m.notified = true
}
ui.Toasts(&m.toaster)`, PageSnippetZh: `m.toaster.Expanded = true
if !m.notified {
    m.toaster.ShowAction("项目已保存", "所有本地更改均已写入。", ui.ToastSuccess, "查看")
    m.toaster.ShowAction("有可用更新", "重启应用后生效。", ui.ToastInfo, "稍后")
    m.toaster.Show("连接已中断", "正在等待网络恢复。", ui.ToastError)
    m.notified = true
}
ui.Toasts(&m.toaster)`},
		{ID: "overview", Title: "总览", Description: "单条、折叠与展开通知栈切换查看。", Height: 420},
	},
}

var (
	sonnerUI = tree.Feature("sonner")
	// The action list's item i belongs to the i-th toast of the stack.
	sonnerAction = tree.Sub(sonnerUI, tree.Name("action"))
)

func (state *State) initializeSonner() { state.flags = 0b111 }

func (state *State) paintSonner(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintSonnerOverview(canvas, theme, size)
		return
	}
	state.drawPage(canvas, theme, size, 520, state.Text("Sonner · 通知堆栈", "Sonner · Notification stack"), func() {
		demo := ui.State[sonnerDemo]("sonner-demo")
		ui.Text(state.Text("生命周期、过期与动画由调用方持有。", "Lifecycle, expiry, and animation belong to the caller.")).FontSize(theme.Metrics.FontSizeS).Muted()
		if !demo.seeded {
			demo.seeded = true
			switch state.exampleID {
			case "default":
				demo.toaster.ShowAction(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess, state.Text("查看", "View"))
			case "expanded":
				demo.toaster.ShowAction(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess, state.Text("查看", "View"))
				demo.toaster.ShowAction(state.Text("有可用更新", "Update available"), state.Text("重启应用后生效。", "Takes effect after the app restarts."), ui.ToastInfo, state.Text("稍后", "Later"))
				demo.toaster.Show(state.Text("连接已中断", "Connection lost"), state.Text("正在等待网络恢复。", "Waiting for the network to recover."), ui.ToastError)
			default:
				demo.toaster.Show(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess)
				demo.toaster.Show(state.Text("有可用更新", "Update available"), state.Text("重启应用后生效。", "Takes effect after the app restarts."), ui.ToastInfo)
				demo.toaster.Show(state.Text("连接已中断", "Connection lost"), state.Text("正在等待网络恢复。", "Waiting for the network to recover."), ui.ToastError)
			}
		}
		// The caller owns the stack's geometry: Expanded keeps it open for a static
		// page, as the pointer resting on it does in an interactive one.
		demo.toaster.Expanded = state.exampleID == "expanded"
		if state.exampleID == "default" {
			label := state.Text("保存项目", "Save project")
			if ui.Button(label).Self(ui.Start).Hit(sonnerAction.At(0), label).Clicked() {
				demo.toaster.ShowAction(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess, state.Text("查看", "View"))
			}
		}
		if demo.toaster.Len() == 0 {
			ui.Text(state.Text("通知已全部关闭。", "All notifications are dismissed.")).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium).Muted()
		}
		ui.Toasts(&demo.toaster)
		if demo.toaster.Len() == 0 {
			state.flags = 0
		} else {
			state.flags = 1<<demo.toaster.Len() - 1
		}
	})
}

var sonnerMode = tree.Sub(tree.Feature("sonner"), tree.Name("mode"))

var sonnerModes = [3]string{"default", "stack", "expanded"}

func sonnerModeAt(value int32) string {
	index := int(value)
	if index < 0 || index >= len(sonnerModes) {
		return sonnerModes[0]
	}
	return sonnerModes[index]
}

func sonnerModeIndex(mode string) int {
	for index, name := range sonnerModes {
		if name == mode {
			return index
		}
	}
	return 0
}

func (state *State) paintSonnerControls() {
	labels := [3][2]string{{"单条", "Single"}, {"折叠", "Stack"}, {"展开", "Expanded"}}
	ui.Flow().Gap(6).Children(func() {
		for index, mode := range sonnerModes {
			label := state.Text(labels[index][0], labels[index][1])
			button := ui.Button(label).Small().Hit(sonnerMode.At(index), label)
			if sonnerModeAt(state.values[1]) == mode {
				button = button.Secondary()
			} else {
				button = button.Ghost()
			}
			if button.Clicked() {
				state.values[1] = int32(index)
			}
		}
	})
}

// paintSonnerOverview shows one stack at a time and rebuilds it when the mode
// changes.
func (state *State) paintSonnerOverview(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	state.drawPage(canvas, theme, size, 520, state.Text("Sonner · 通知堆栈", "Sonner · Notification stack"), func() {
		state.paintSonnerControls()
		mode := sonnerModeAt(state.values[1])
		demo := ui.State[sonnerDemo]("sonner-overview")
		if !demo.seeded || demo.shownType != int32(sonnerModeIndex(mode)) {
			demo.seeded, demo.shownType = true, int32(sonnerModeIndex(mode))
			demo.toaster = ui.Toaster{}
			state.seedSonnerMode(&demo.toaster, mode)
		}
		ui.Text(state.Text("生命周期、过期与动画由调用方持有。", "Lifecycle, expiry, and animation belong to the caller.")).FontSize(theme.Metrics.FontSizeS).Muted()
		demo.toaster.Expanded = mode == "expanded"
		if mode == "default" {
			label := state.Text("保存项目", "Save project")
			if ui.Button(label).Self(ui.Start).Hit(sonnerAction.At(0), label).Clicked() {
				demo.toaster.ShowAction(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess, state.Text("查看", "View"))
			}
		}
		if demo.toaster.Len() == 0 {
			ui.Text(state.Text("通知已全部关闭。", "All notifications are dismissed.")).FontSize(theme.Metrics.FontSizeM).Weight(gfx.WeightMedium).Muted()
		}
		ui.Toasts(&demo.toaster)
		if demo.toaster.Len() == 0 {
			state.flags = 0
		} else {
			state.flags = 1<<demo.toaster.Len() - 1
		}
	})
}

// seedSonnerMode fills a fresh stack with one mode's notifications.
func (state *State) seedSonnerMode(toaster *ui.Toaster, mode string) {
	switch mode {
	case "expanded":
		toaster.ShowAction(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess, state.Text("查看", "View"))
		toaster.ShowAction(state.Text("有可用更新", "Update available"), state.Text("重启应用后生效。", "Takes effect after the app restarts."), ui.ToastInfo, state.Text("稍后", "Later"))
		toaster.Show(state.Text("连接已中断", "Connection lost"), state.Text("正在等待网络恢复。", "Waiting for the network to recover."), ui.ToastError)
	default:
		toaster.Show(state.Text("项目已保存", "Project saved"), state.Text("所有本地更改均已写入。", "All local changes are written."), ui.ToastSuccess)
		toaster.Show(state.Text("有可用更新", "Update available"), state.Text("重启应用后生效。", "Takes effect after the app restarts."), ui.ToastInfo)
		toaster.Show(state.Text("连接已中断", "Connection lost"), state.Text("正在等待网络恢复。", "Waiting for the network to recover."), ui.ToastError)
	}
}
