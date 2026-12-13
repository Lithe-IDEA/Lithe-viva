package componentdemo

import (
	"strings"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

var fieldComponent = Component{
	ID: "field", Title: "Field", Category: "Forms", Summary: "标签、说明、错误与调用方控件槽的结构化字段。",
	paint: (*State).paintField,
	editable: func(exampleID string) (editableField, bool) {
		return editableField{ID: fieldInput, Initial: fieldInitial(exampleID)}, true
	},
	Examples: []Example{
		{ID: "default", Title: "垂直字段", Description: "生产 Field 返回控件槽，预览填入生产 Input。", Snippet: `email := tree.ID(page, "email")
field := components.BeginField(canvas, theme, bounds).For(email)
control := field.Paint("Work email", "Used only for release notifications.", "")
components.PaintInput(canvas, theme, control, components.InputSnapshot{
    ID: email, Label: "Work email", Value: value,
})`, PageSnippet: `m.field.Description = "Used only for release notifications."
// m.email starts as "team@viva.dev".
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`, PageSnippetZh: `m.field.Description = "Used only for release notifications."
// m.email starts as "team@viva.dev".
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`},
		{ID: "orientations", Title: "响应式方向", Description: "窄窗口垂直，宽窗口切换为水平布局。", Snippet: `email := tree.ID(page, "email")
field := components.BeginField(canvas, theme, bounds).For(email).
    Orientation(components.FieldResponsive)
control := field.Paint("Work email", "Used only for release notifications.", "")
components.PaintInput(canvas, theme, control, components.InputSnapshot{
    ID: email, Label: "Work email", Value: value,
})`, PageSnippet: `m.field.Description = "Used only for release notifications."
m.field.Orientation = ui.FieldResponsive
// m.email starts as "team@viva.dev".
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`, PageSnippetZh: `m.field.Description = "Used only for release notifications."
m.field.Orientation = ui.FieldResponsive
// m.email starts as "team@viva.dev".
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`},
		{ID: "invalid", Title: "错误状态", Description: "必填、无效元数据与无效输入保持一致。", Snippet: `email := tree.ID(page, "email")
invalid := !strings.Contains(value, "@")
field := components.BeginField(canvas, theme, bounds).For(email).Required()
errorText := ""
if invalid {
    field = field.Invalid()
    errorText = "Enter a valid work email."
}
control := field.Paint("Work email", "Used only for release notifications.", errorText)
components.PaintInput(canvas, theme, control, components.InputSnapshot{
    ID: email, Label: "Work email", Value: value, Invalid: invalid,
})`, PageSnippet: `// m.email starts as "team".
m.field.Description = "Used only for release notifications."
m.field.Required = true
m.field.Invalid = !strings.Contains(m.email, "@")
if m.field.Invalid {
    m.field.Error = "Enter a valid work email."
}
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`, PageSnippetZh: `// m.email starts as "team".
m.field.Description = "Used only for release notifications."
m.field.Required = true
m.field.Invalid = !strings.Contains(m.email, "@")
if m.field.Invalid {
    m.field.Error = "Enter a valid work email."
}
ui.FormField(&m.field, "Work email").Children(func() {
    ui.TextField(&m.email, "Work email", "")
})`},
		{ID: "overview", Title: "总览", Description: "垂直、响应式与错误状态切换查看。", Height: 168},
	},
}

var (
	fieldUI    = tree.Feature("field")
	fieldInput = tree.ID(fieldUI, "input")
)

// fieldInitial is the field's starting text. The error example starts without
// an "@", so its error is real and clears once the address is complete.
func fieldInitial(exampleID string) string {
	if exampleID == "invalid" {
		return "team"
	}
	return "team@viva.dev"
}

var fieldMode = tree.Sub(tree.Feature("field"), tree.Name("mode"))

var fieldModes = [3]string{"default", "orientations", "invalid"}

func fieldModeAt(value int32) string {
	index := int(value)
	if index < 0 || index >= len(fieldModes) {
		return fieldModes[0]
	}
	return fieldModes[index]
}

func (state *State) paintFieldControls() {
	labels := [3][2]string{{"垂直", "Vertical"}, {"响应式", "Responsive"}, {"错误", "Invalid"}}
	ui.Flow().Gap(6).Children(func() {
		for index, mode := range fieldModes {
			label := state.Text(labels[index][0], labels[index][1])
			button := ui.Button(label).Small().Hit(fieldMode.At(index), label)
			if fieldModeAt(state.values[1]) == mode {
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

func (state *State) paintField(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size) {
	if state.exampleID == "overview" {
		state.paintFieldMode(canvas, theme, size, fieldModeAt(state.values[1]), true)
		return
	}
	state.paintFieldMode(canvas, theme, size, state.exampleID, false)
}

func (state *State) paintFieldMode(canvas *gfx.Canvas, theme gfx.Theme, size gfx.Size, mode string, withControls bool) {
	initial := fieldInitial(mode)
	state.drawPage(canvas, theme, size, 600, state.Text("Field · 结构化字段", "Field · Structured field"), func() {
		if withControls {
			state.paintFieldControls()
			mode = fieldModeAt(state.values[1])
			initial = fieldInitial(mode)
		}
		field := ui.State[ui.Field]("email")
		form := ui.State[ui.FormFieldState]("field")
		state.bindPageField(field, initial)
		form.Description = "Used only for release notifications."
		form.For = fieldInput
		if mode == "orientations" {
			form.Orientation = ui.FieldResponsive
		}
		if mode == "invalid" {
			field.Invalid = !strings.Contains(field.Text(), "@")
			form.Invalid = field.Invalid
			form.Required = true
			form.Error = ""
			if field.Invalid {
				form.Error = "Enter a valid work email."
			}
		}
		ui.FormField(form, "Work email").Children(func() {
			ui.TextField(field, "Work email", "", ui.WithID(fieldInput)).ReadOnly(!state.editing)
		})
	})
}
