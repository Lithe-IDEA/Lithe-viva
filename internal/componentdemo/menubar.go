package componentdemo

import (
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/menubar"
)

var menubarComponent = Component{
	ID: "menubar", Title: "Menubar", Category: "Navigation", Summary: "持久菜单栏与调用方控制的弹出内容。",
	paint: (*State).paintMenubar,
	Examples: []Example{
		{ID: "default", Title: "文件菜单", Description: "点击 File 打开生产 MenubarContent。", Snippet: `file := tree.ID(page, "file")
bar := components.BeginMenubar(canvas, theme, bounds)
bar.AddTrigger(components.MenubarTrigger{ID: file, Label: "File", Open: open})
bar.AddTrigger(components.MenubarTrigger{ID: tree.ID(page, "view"), Label: "View"})
if open {
    options := components.MenubarOverlayOptions{Layer: 2, DismissID: file}
    content := components.BeginMenubarContent(canvas, theme, popup, options)
    content.AddItem(components.MenubarItem{ID: tree.ID(page, "new"), Label: "New window"})
    content.End()
}
if canvas.Clicked(file) {
    open = !open
}`,
			PageSnippet: `// m.menubar.Selected holds the row chosen during the last paint.
file, view, help := ui.ID(), ui.ID(), ui.ID()
newWindow, showGrid, deleteItem, reload := ui.ID(), ui.ID(), ui.ID(), ui.ID()
bar := &m.menubar
if bar.Selected == showGrid {
    m.grid = !m.grid
    bar.Selected = gfx.ID{}
}
bar.Reset()
bar.Trigger(file, "File").
    Item(newWindow, "New window").Shortcut("⌘N").
    Item(showGrid, "Show grid").Checkbox(m.grid).
    Separator().
    Item(deleteItem, "Delete workspace").Danger()
bar.Trigger(view, "View").Item(reload, "Reload")
bar.Trigger(help, "Help")
menubar.View("Menubar", bar).FillWidth().Height(ui.PageTheme().Metrics.ControlHeight)`,
			PageSnippetZh: `// m.menubar.Selected 保存上一次绘制中选中的行。
file, view, help := ui.ID(), ui.ID(), ui.ID()
newWindow, showGrid, deleteItem, reload := ui.ID(), ui.ID(), ui.ID(), ui.ID()
bar := &m.menubar
if bar.Selected == showGrid {
    m.grid = !m.grid
    bar.Selected = gfx.ID{}
}
bar.Reset()
bar.Trigger(file, "File").
    Item(newWindow, "New window").Shortcut("⌘N").
    Item(showGrid, "Show grid").Checkbox(m.grid).
    Separator().
    Item(deleteItem, "Delete workspace").Danger()
bar.Trigger(view, "View").Item(reload, "Reload")
bar.Trigger(help, "Help")
menubar.View("Menubar", bar).FillWidth().Height(ui.PageTheme().Metrics.ControlHeight)`},
		{ID: "states", Title: "菜单项状态", Description: "复选、禁用和危险菜单项。", Snippet: `options := components.MenubarOverlayOptions{
    Layer: 2, DismissID: tree.ID(page, "file"),
}
content := components.BeginMenubarContent(canvas, theme, popup, options)
content.AddItem(components.MenubarItem{
    ID: tree.ID(page, "grid"), Label: "Show grid",
    Kind: components.MenubarCheckbox, Checked: grid,
})
content.AddSeparator()
content.AddItem(components.MenubarItem{
    ID: tree.ID(page, "delete"), Label: "Delete workspace",
    Variant: components.MenubarItemDestructive, Disabled: true,
})
content.End()`,
			PageSnippet: `file, view, help := ui.ID(), ui.ID(), ui.ID()
newWindow, showGrid, deleteItem, reload := ui.ID(), ui.ID(), ui.ID(), ui.ID()
bar := &m.menubar
if bar.Selected == showGrid {
    m.grid = !m.grid
    bar.Selected = gfx.ID{}
}
bar.Reset()
bar.Open = file
bar.Trigger(file, "File").
    Item(newWindow, "New window").Shortcut("⌘N").
    Item(showGrid, "Show grid").Checkbox(m.grid).
    Separator().
    Item(deleteItem, "Delete workspace").Danger().Disabled()
bar.Trigger(view, "View").Item(reload, "Reload")
bar.Trigger(help, "Help").Disabled()
menubar.View("Menubar", bar).FillWidth().Height(ui.PageTheme().Metrics.ControlHeight)`,
			PageSnippetZh: `file, view, help := ui.ID(), ui.ID(), ui.ID()
newWindow, showGrid, deleteItem, reload := ui.ID(), ui.ID(), ui.ID(), ui.ID()
bar := &m.menubar
if bar.Selected == showGrid {
    m.grid = !m.grid
    bar.Selected = gfx.ID{}
}
bar.Reset()
bar.Open = file
bar.Trigger(file, "File").
    Item(newWindow, "New window").Shortcut("⌘N").
    Item(showGrid, "Show grid").Checkbox(m.grid).
    Separator().
    Item(deleteItem, "Delete workspace").Danger().Disabled()
bar.Trigger(view, "View").Item(reload, "Reload")
bar.Trigger(help, "Help").Disabled()
menubar.View("Menubar", bar).FillWidth().Height(ui.PageTheme().Metrics.ControlHeight)`},
		{ID: "overview", Title: "总览", Description: "文件菜单与菜单项状态切换查看。", Height: 320},
	},
}

var (
	menubarUI    = tree.Feature("menubar")
	menubarFile  = tree.ID(menubarUI, "file")
	menubarView  = tree.ID(menubarUI, "view")
	menubarHelp  = tree.ID(menubarUI, "help")
	menubarGrid  = tree.ID(menubarUI, "grid")
	menubarFocus = tree.ID(menubarUI, "focus")
	menubarDrop  = tree.ID(menubarUI, "dismiss")
	// menubarItem's item i is the i-th plain item of the menu.
	menubarItem = tree.Sub(menubarUI, tree.Name("item"))

	// menubarDemo is the preview's page control. The preview has one menubar.
	menubarDemo      menubar.State
	menubarDemoState *State
)

var menubarMode = tree.Sub(tree.Feature("menubar"), tree.Name("mode"))

var menubarModes = [2]string{"default", "states"}

func menubarModeAt(value int32) string {
	index := int(value)
	if index < 0 || index >= len(menubarModes) {
		return menubarModes[0]
	}
	return menubarModes[index]
}

func (state *State) paintMenubarControls() {
	labels := [2][2]string{{"文件菜单", "File menu"}, {"菜单项状态", "Item states"}}
	ui.Flow().Gap(6).Children(func() {
		for index, mode := range menubarModes {
			label := state.Text(labels[index][0], labels[index][1])
			button := ui.Button(label).Small().Hit(menubarMode.At(index), label)
			if menubarModeAt(state.values[1]) == mode {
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

func (state *State) paintMenubar(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	overview := state.exampleID == "overview"
	mode := state.exampleID
	if overview {
		mode = menubarModeAt(state.values[1])
	}
	bar := &menubarDemo
	if menubarDemoState != state {
		menubarDemoState = state
		bar.Open, bar.Selected = gfx.ID{}, gfx.ID{}
	}
	open := state.flags&3 != 0 || mode == "states"
	bar.Scope = menubarFocus
	bar.DismissID = menubarDrop
	bar.Layer = 2
	if mode == "states" {
		bar.Open = menubarFile
	}
	bar.Reset()
	bar.Trigger(menubarFile, "File").
		Item(menubarItem.At(0), "New window").Shortcut("⌘N").
		Item(menubarGrid, "Show grid").Checkbox(state.flags&4 != 0).
		Separator().
		Item(menubarItem.At(1), "Delete workspace").Destructive()
	if mode == "states" {
		bar.Disabled()
	}
	bar.Trigger(menubarView, "View").Item(menubarItem.At(2), "Reload")
	bar.Trigger(menubarHelp, "Help")
	if mode == "states" {
		bar.Disabled()
	}

	state.drawPage(canvas, theme, size, 560, state.Text("Menubar · 桌面菜单", "Menubar · Desktop menu"), func() {
		if overview {
			state.paintMenubarControls()
		}
		if !open {
			ui.Text(state.Text("点击 File 查看弹出菜单。", "Click File to open the popup menu.")).FontSize(theme.Metrics.FontSizeS).Muted()
		}
		menubar.View("Menubar", bar).FillWidth().Height(theme.Metrics.ControlHeight)
	})

	// Mirror the control's caller-owned state into the demo's flags, which the
	// tests and the caption read.
	state.flags &^= 3
	switch bar.Open {
	case menubarFile:
		state.flags |= 1
	case menubarView:
		state.flags |= 2
	}
	if selected := bar.Selected; !selected.IsZero() {
		if selected == menubarGrid {
			state.flags ^= 4
		}
		bar.Selected = gfx.ID{}
	}
}
