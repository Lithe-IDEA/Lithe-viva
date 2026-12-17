//go:build darwin || linux

package capi_test

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/capi"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

// The parity harness compares the same scene declared two ways: through a real
// C plugin slot (capi/testdata/viva_client.c) and as plain Go controls in a
// page. Every step is driven identically on both pages; visible labels, hit
// rectangles, keyboard focus and (when an offscreen renderer is available)
// the rendered pixels must match. Nothing is compared against a checked-in
// image, so the test says the two declarations agree on the machine running
// it rather than pinning one machine's fonts.

const parityEpsilon = 0.01

type parityLabel struct {
	Value    string
	Bounds   gfx.Rect
	FontSize float32
	Weight   float32
	Color    gfx.Color
}

type parityHit struct {
	Label     string
	Value     string
	Role      gfx.Role
	Bounds    gfx.Rect
	Focusable bool
	Disabled  bool
	SkipTab   bool
	Offscreen bool
}

type parityFrame struct {
	Name    string
	Labels  []parityLabel
	Hits    []parityHit
	Focused string
	Image   *image.RGBA
}

type parityPage struct {
	t       *testing.T
	session *headless.Session
	driver  *app.Driver
	noImage bool
}

func parityAppColor(c gfx.Color) app.Color {
	return app.Color{Red: float64(c.Red), Green: float64(c.Green), Blue: float64(c.Blue), Alpha: float64(c.Alpha)}
}

func openParityPage(t *testing.T, view func(), width, height int, theme gfx.Theme, scale float64) *parityPage {
	t.Helper()
	page := ui.NewPage(ui.PageConfig{View: view, Theme: &theme})
	cfg := app.Config{
		Width: width, Height: height,
		ClearColor:  parityAppColor(theme.Background),
		Invalidator: new(app.Invalidator),
	}
	session, err := headless.Open(desktop.Configure(page, cfg), nil, headless.Options{Scale: scale})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	t.Cleanup(session.Close)
	return &parityPage{t: t, session: session, driver: session.Driver()}
}

func (p *parityPage) observe(name string, wantPixels bool) parityFrame {
	p.t.Helper()
	snap := p.driver.Snapshot()
	frame := parityFrame{Name: name, Focused: focusedLabel(snap)}
	for _, label := range snap.Labels {
		frame.Labels = append(frame.Labels, parityLabel{
			Value: label.Value, Bounds: label.Bounds,
			FontSize: label.FontSize, Weight: label.Weight, Color: label.Color,
		})
	}
	for _, hit := range snap.Hits {
		if hit.IsLabel || hit.Backdrop || hit.Block || hit.ID.IsZero() {
			continue
		}
		frame.Hits = append(frame.Hits, parityHit{
			Label: hit.Label, Value: hit.Value, Role: hit.Role, Bounds: hit.Bounds,
			Focusable: hit.Focusable, Disabled: hit.Disabled, SkipTab: hit.SkipTab, Offscreen: hit.Offscreen,
		})
	}
	if wantPixels && !p.noImage {
		picture, err := p.session.Image()
		switch {
		case errors.Is(err, headless.ErrNoRenderer):
			p.noImage = true
			p.t.Logf("parity: pixel comparison unavailable in this build (%v)", err)
		case err != nil:
			p.t.Fatalf("parity %s: Image: %v", name, err)
		default:
			frame.Image = picture
		}
	}
	return frame
}

type parityStep struct {
	Name       string
	Run        func(t *testing.T, p *parityPage)
	Pixels     bool
	WantFocus  string
	WantLabels []string
	WantAbsent []string
}

func (s parityStep) verify(t *testing.T, frame parityFrame) {
	t.Helper()
	if s.WantFocus != "" && frame.Focused != s.WantFocus {
		t.Fatalf("%s: focus = %q, want %q", s.Name, frame.Focused, s.WantFocus)
	}
	for _, want := range s.WantLabels {
		found := false
		for _, label := range frame.Labels {
			if label.Value == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s: missing label %q; have %v", s.Name, want, parityLabelValues(frame))
		}
	}
	for _, absent := range s.WantAbsent {
		for _, label := range frame.Labels {
			if label.Value == absent {
				t.Fatalf("%s: unexpected label %q; have %v", s.Name, absent, parityLabelValues(frame))
			}
		}
	}
}

func parityLabelValues(frame parityFrame) []string {
	out := make([]string, 0, len(frame.Labels))
	for _, label := range frame.Labels {
		out = append(out, label.Value)
	}
	return out
}

func parityTab(shift bool) func(*testing.T, *parityPage) {
	return func(t *testing.T, p *parityPage) {
		var modifiers gfx.Modifiers
		if shift {
			modifiers = gfx.ModifierShift
		}
		if err := p.driver.Key(gfx.KeyTab, modifiers); err != nil {
			t.Fatalf("Tab: %v", err)
		}
	}
}

func parityKey(key gfx.Key) func(*testing.T, *parityPage) {
	return func(t *testing.T, p *parityPage) {
		if err := p.driver.Key(key, 0); err != nil {
			t.Fatalf("key %v: %v", key, err)
		}
	}
}

func parityClick(label string) func(*testing.T, *parityPage) {
	return func(t *testing.T, p *parityPage) {
		clickLabel(t, p.driver, label)
	}
}

func parityPaint(t *testing.T, p *parityPage) {
	t.Helper()
	if err := p.driver.Paint(); err != nil {
		t.Fatalf("Paint: %v", err)
	}
}

func parityResize(width, height int) func(*testing.T, *parityPage) {
	return func(t *testing.T, p *parityPage) {
		if err := p.driver.Resize(width, height); err != nil {
			t.Fatalf("Resize(%d,%d): %v", width, height, err)
		}
		if err := p.driver.Paint(); err != nil {
			t.Fatalf("Paint after Resize: %v", err)
		}
	}
}

func runParitySteps(t *testing.T, page *parityPage, steps []parityStep) []parityFrame {
	t.Helper()
	frames := []parityFrame{page.observe("initial", true)}
	for _, step := range steps {
		step.Run(t, page)
		frame := page.observe(step.Name, step.Pixels)
		step.verify(t, frame)
		frames = append(frames, frame)
	}
	return frames
}

func closeEnough(a, b float32) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= parityEpsilon
}

func compareRect(t *testing.T, where string, got, want gfx.Rect) {
	t.Helper()
	if !closeEnough(got.X, want.X) || !closeEnough(got.Y, want.Y) ||
		!closeEnough(got.Width, want.Width) || !closeEnough(got.Height, want.Height) {
		t.Fatalf("%s: rect %+v, want %+v (tolerance %g)", where, got, want, parityEpsilon)
	}
}

func compareParityFrames(t *testing.T, goFrame, cFrame parityFrame) {
	t.Helper()
	stage := goFrame.Name
	if len(goFrame.Labels) != len(cFrame.Labels) {
		t.Fatalf("%s: %d painted labels in Go, %d in C\n  Go: %v\n  C:  %v",
			stage, len(goFrame.Labels), len(cFrame.Labels), parityLabelValues(goFrame), parityLabelValues(cFrame))
	}
	for i := range goFrame.Labels {
		g, c := goFrame.Labels[i], cFrame.Labels[i]
		if g.Value != c.Value {
			t.Fatalf("%s: label %d = %q in Go, %q in C", stage, i, g.Value, c.Value)
		}
		if !closeEnough(c.Bounds.X, g.Bounds.X) || !closeEnough(c.Bounds.Y, g.Bounds.Y) ||
			!closeEnough(c.Bounds.Width, g.Bounds.Width) || !closeEnough(c.Bounds.Height, g.Bounds.Height) {
			t.Fatalf("%s: label %q rect %+v in C, %+v in Go (tolerance %g)\n  Go labels: %+v\n  C labels:  %+v",
				stage, g.Value, c.Bounds, g.Bounds, parityEpsilon, goFrame.Labels, cFrame.Labels)
		}
		if !closeEnough(c.FontSize, g.FontSize) || !closeEnough(c.Weight, g.Weight) {
			t.Fatalf("%s: label %q font size/weight = (%g,%g) in C, (%g,%g) in Go",
				stage, g.Value, c.FontSize, c.Weight, g.FontSize, g.Weight)
		}
		if c.Color != g.Color {
			t.Fatalf("%s: label %q color = %+v in C, %+v in Go", stage, g.Value, c.Color, g.Color)
		}
	}
	if len(goFrame.Hits) != len(cFrame.Hits) {
		t.Fatalf("%s: %d hits in Go, %d in C\n  Go: %+v\n  C:  %+v",
			stage, len(goFrame.Hits), len(cFrame.Hits), goFrame.Hits, cFrame.Hits)
	}
	for i := range goFrame.Hits {
		g, c := goFrame.Hits[i], cFrame.Hits[i]
		if g.Label != c.Label || g.Value != c.Value || g.Role != c.Role {
			t.Fatalf("%s: hit %d = %q/%q/%v in Go, %q/%q/%v in C",
				stage, i, g.Label, g.Value, g.Role, c.Label, c.Value, c.Role)
		}
		compareRect(t, fmt.Sprintf("%s: hit %q", stage, g.Label), c.Bounds, g.Bounds)
		if g.Focusable != c.Focusable || g.Disabled != c.Disabled || g.SkipTab != c.SkipTab || g.Offscreen != c.Offscreen {
			t.Fatalf("%s: hit %q flags differ: Go focusable=%v disabled=%v skipTab=%v offscreen=%v; C focusable=%v disabled=%v skipTab=%v offscreen=%v",
				stage, g.Label, g.Focusable, g.Disabled, g.SkipTab, g.Offscreen,
				c.Focusable, c.Disabled, c.SkipTab, c.Offscreen)
		}
	}
	if goFrame.Focused != cFrame.Focused {
		t.Fatalf("%s: focus = %q in Go, %q in C", stage, goFrame.Focused, cFrame.Focused)
	}
	switch {
	case goFrame.Image == nil && cFrame.Image == nil:
	case goFrame.Image == nil || cFrame.Image == nil:
		t.Fatalf("%s: one page rendered pixels and the other did not", stage)
	default:
		compareParityPixels(t, stage, goFrame.Image, cFrame.Image)
	}
}

func compareParityPixels(t *testing.T, stage string, goImg, cImg *image.RGBA) {
	t.Helper()
	if goImg.Bounds() != cImg.Bounds() {
		t.Fatalf("%s: image bounds %v in Go, %v in C", stage, goImg.Bounds(), cImg.Bounds())
	}
	bounds := goImg.Bounds()
	diffPixels, maxDelta := 0, 0
	firstX, firstY := -1, -1
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			goOff := goImg.PixOffset(x, y)
			cOff := cImg.PixOffset(x, y)
			pixelDiffers := false
			for channel := 0; channel < 4; channel++ {
				d := int(goImg.Pix[goOff+channel]) - int(cImg.Pix[cOff+channel])
				if d < 0 {
					d = -d
				}
				if d > 0 {
					pixelDiffers = true
					if d > maxDelta {
						maxDelta = d
					}
				}
			}
			if pixelDiffers {
				diffPixels++
				if firstX < 0 {
					firstX, firstY = x, y
				}
			}
		}
	}
	if diffPixels == 0 {
		return
	}
	dir := t.TempDir()
	goPath := filepath.Join(dir, "go.png")
	cPath := filepath.Join(dir, "c.png")
	writeParityPNG(t, goPath, goImg)
	writeParityPNG(t, cPath, cImg)
	t.Fatalf("%s: %d pixels differ (max channel delta %d), first at (%d,%d); wrote %s and %s",
		stage, diffPixels, maxDelta, firstX, firstY, goPath, cPath)
}

func writeParityPNG(t *testing.T, path string, picture *image.RGBA) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(file, picture); err != nil {
		_ = file.Close()
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

// parityMirror declares in Go exactly what testdata/viva_client.c declares
// through the C ABI, with the same state transitions.
type parityMirror struct {
	tasks  int
	done   []bool
	clicks int
	badge  string
}

func newParityMirror(tasks int) *parityMirror {
	return &parityMirror{tasks: tasks, done: make([]bool, tasks), badge: "on"}
}

func (m *parityMirror) body() {
	ui.Key("parity-mirror:1")
	ui.Column().Grow(1).Gap(8).Children(func() {
		ui.Text("C: tasks")
		for i := 0; i < m.tasks; i++ {
			i := i
			ui.Key(fmt.Sprintf("%d", 10+i))
			ui.Row().Grow(0).Gap(6).Children(func() {
				ui.Key("1")
				label := fmt.Sprintf("Mark done %d", i+1)
				if m.done[i] {
					label = fmt.Sprintf("Undo %d", i+1)
				}
				if ui.Button(label).Clicked() {
					m.done[i] = !m.done[i]
					m.clicks++
				}
			})
		}
		done := 0
		for i := 0; i < m.tasks; i++ {
			if m.done[i] {
				done++
			}
		}
		ui.Text(fmt.Sprintf("Completed: %d / Clicks: %d", done, m.clicks))
		ui.Key("3")
		ui.Column().Grow(0).Gap(4).Children(func() {
			ui.Text("Badge: " + m.badge)
		})
	})
}

// parityHost is the Go page around the scene: Go controls, the C slot or its
// Go mirror, then Go controls.
type parityHost struct {
	slot     *capi.Instance
	mirror   *parityMirror
	tick     int
	goClicks int
	footer   int
}

func (h *parityHost) View() {
	h.tick++
	ui.Column().Fill().Pad(16).Gap(8).Children(func() {
		ui.Text("Go: header")
		ui.Text(fmt.Sprintf("Go tick: %d", h.tick))
		if ui.Button("Go +1").Clicked() {
			h.goClicks++
		}
		if h.mirror != nil {
			h.mirror.body()
		} else {
			h.slot.View()
		}
		ui.Text(fmt.Sprintf("Go clicks: %d", h.goClicks))
		if ui.Button("Go footer").Clicked() {
			h.footer++
		}
		ui.Text("Go: tail")
	})
}

func mixedParitySteps() []parityStep {
	return []parityStep{
		{Name: "tab to Go +1", Run: parityTab(false), WantFocus: "Go +1"},
		{Name: "tab to first C button", Run: parityTab(false), WantFocus: "Mark done 1", Pixels: true},
		{Name: "tab to second C button", Run: parityTab(false), WantFocus: "Mark done 2"},
		{Name: "tab to third C button", Run: parityTab(false), WantFocus: "Mark done 3"},
		{Name: "enter activates third C button", Run: parityKey(gfx.KeyEnter), WantFocus: "Undo 3",
			WantLabels: []string{"Undo 3", "Completed: 1 / Clicks: 1"}, Pixels: true},
		{Name: "paint keeps undo", Run: parityPaint, WantLabels: []string{"Undo 3"}, Pixels: true},
		{Name: "tab to Go footer", Run: parityTab(false), WantFocus: "Go footer"},
		{Name: "tab wraps to Go +1", Run: parityTab(false), WantFocus: "Go +1"},
		{Name: "shift+tab back to Go footer", Run: parityTab(true), WantFocus: "Go footer"},
		{Name: "shift+tab back to renamed C button", Run: parityTab(true), WantFocus: "Undo 3"},
		{Name: "click first C button", Run: parityClick("Mark done 1"), WantLabels: []string{"Completed: 2 / Clicks: 2"}, Pixels: true},
		{Name: "paint after click", Run: parityPaint, WantLabels: []string{"Undo 1"}, Pixels: true},
		{Name: "click undo", Run: parityClick("Undo 1"), WantLabels: []string{"Completed: 1 / Clicks: 3"}},
		{Name: "paint after undo", Run: parityPaint, WantLabels: []string{"Mark done 1"}, WantAbsent: []string{"Undo 1"}, Pixels: true},
		{Name: "click Go +1", Run: parityClick("Go +1"), WantLabels: []string{"Go clicks: 1"}},
		{Name: "resize narrow", Run: parityResize(340, 300), Pixels: true},
		{Name: "resize wide", Run: parityResize(760, 520), Pixels: true},
	}
}

func TestParityMixedClientMatchesGo(t *testing.T) {
	viewports := []struct {
		name          string
		width, height int
	}{
		{"standard", 520, 420},
		{"narrow", 340, 300},
		{"wide", 760, 520},
	}
	themes := []struct {
		name string
		dark bool
	}{
		{"light", false},
		{"dark", true},
	}
	for _, viewport := range viewports {
		for _, themeChoice := range themes {
			viewport, themeChoice := viewport, themeChoice
			t.Run(viewport.name+"/"+themeChoice.name, func(t *testing.T) {
				theme := gfx.LightTheme()
				if themeChoice.dark {
					theme = gfx.DarkTheme()
				}
				steps := mixedParitySteps()

				goHost := &parityHost{mirror: newParityMirror(3)}
				goPage := openParityPage(t, goHost.View, viewport.width, viewport.height, theme, 1)
				goFrames := runParitySteps(t, goPage, steps)

				slot := mount(t, 3, 0)
				cHost := &parityHost{slot: slot}
				cPage := openParityPage(t, cHost.View, viewport.width, viewport.height, theme, 1)
				cFrames := runParitySteps(t, cPage, steps)

				if len(goFrames) != len(cFrames) {
					t.Fatalf("captured %d Go frames and %d C frames", len(goFrames), len(cFrames))
				}
				for i := range goFrames {
					compareParityFrames(t, goFrames[i], cFrames[i])
				}
				if err := slot.Close(); err != nil {
					t.Fatalf("slot.Close: %v", err)
				}
			})
		}
	}
}

// paritySceneClient compiles testdata/parity_client.c into its own shared
// library. The existing viva_client.c is reused where it fits; this second
// client adds a Row with several children, which a one-child Row cannot
// distinguish from a Column.
func paritySceneClient(t *testing.T) library {
	t.Helper()
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	cc := os.Getenv("CC")
	if cc == "" {
		cc = "cc"
	}
	args := []string{"-O2", "-Wall", "-Wextra", "-Werror", "-std=c11", "-I", root}
	name := "libviva_parity.dylib"
	if runtime.GOOS == "darwin" {
		args = append(args, "-dynamiclib")
	} else {
		args = append(args, "-shared", "-fPIC")
		name = "libviva_parity.so"
	}
	path := filepath.Join(t.TempDir(), name)
	args = append(args, filepath.Join(root, "testdata", "parity_client.c"), "-o", path)
	if out, err := exec.Command(cc, args...).CombinedOutput(); err != nil {
		t.Fatalf("build parity client: %v\n%s", err, out)
	}
	lib, err := openLibrary(path)
	if err != nil {
		t.Fatalf("load parity client: %v", err)
	}
	t.Cleanup(lib.close)
	return lib
}

// parityRowScene declares in Go what testdata/parity_client.c declares through
// the C ABI: Rows with several children, a nested Column, Text and Buttons.
func parityRowScene() {
	ui.Key("parity-scene:1")
	ui.Column().Grow(1).Gap(6).Children(func() {
		ui.Text("Parity: root")
		ui.Key("2")
		ui.Row().Grow(0).Gap(8).Children(func() {
			ui.Text("Row one: text")
			ui.Key("2")
			if ui.Button("Row one: A").Clicked() {
			}
			ui.Key("3")
			if ui.Button("Row one: B").Clicked() {
			}
		})
		ui.Key("3")
		ui.Row().Grow(0).Gap(12).Children(func() {
			ui.Key("1")
			ui.Column().Grow(0).Gap(2).Children(func() {
				ui.Text("Inner: text")
				ui.Key("2")
				if ui.Button("Inner: button").Clicked() {
				}
			})
			ui.Text("Row two: tail")
		})
		ui.Text("Parity: end")
	})
}

type paritySceneHost struct {
	slot    *capi.Instance
	goScene bool
}

func (h *paritySceneHost) View() {
	ui.Column().Fill().Pad(16).Gap(8).Children(func() {
		ui.Text("Go: above")
		if h.goScene {
			parityRowScene()
		} else {
			h.slot.View()
		}
		ui.Text("Go: below")
	})
}

func parityRowSteps() []parityStep {
	return []parityStep{
		{Name: "tab to first row button", Run: parityTab(false), WantFocus: "Row one: A", Pixels: true},
		{Name: "tab to second row button", Run: parityTab(false), WantFocus: "Row one: B"},
		{Name: "tab to nested button", Run: parityTab(false), WantFocus: "Inner: button", Pixels: true},
		{Name: "tab wraps to first row button", Run: parityTab(false), WantFocus: "Row one: A"},
		{Name: "shift+tab to nested button", Run: parityTab(true), WantFocus: "Inner: button"},
		{Name: "click second row button", Run: parityClick("Row one: B"), Pixels: true},
	}
}

func TestParityRowSceneMatchesGo(t *testing.T) {
	viewports := []struct {
		name          string
		width, height int
	}{
		{"standard", 520, 420},
		{"narrow", 340, 300},
	}
	themes := []struct {
		name string
		dark bool
	}{
		{"light", false},
		{"dark", true},
	}
	lib := paritySceneClient(t)
	for _, viewport := range viewports {
		for _, themeChoice := range themes {
			viewport, themeChoice := viewport, themeChoice
			t.Run(viewport.name+"/"+themeChoice.name, func(t *testing.T) {
				theme := gfx.LightTheme()
				if themeChoice.dark {
					theme = gfx.DarkTheme()
				}
				steps := parityRowSteps()

				goHost := &paritySceneHost{goScene: true}
				goPage := openParityPage(t, goHost.View, viewport.width, viewport.height, theme, 1)
				goFrames := runParitySteps(t, goPage, steps)

				slot, err := capi.Mount(lib.entry)
				if err != nil {
					t.Fatalf("Mount parity client: %v", err)
				}
				t.Cleanup(func() { _ = slot.Close() })
				cHost := &paritySceneHost{slot: slot}
				cPage := openParityPage(t, cHost.View, viewport.width, viewport.height, theme, 1)
				cFrames := runParitySteps(t, cPage, steps)

				if len(goFrames) != len(cFrames) {
					t.Fatalf("captured %d Go frames and %d C frames", len(goFrames), len(cFrames))
				}
				for i := range goFrames {
					compareParityFrames(t, goFrames[i], cFrames[i])
				}
				if err := slot.Close(); err != nil {
					t.Fatalf("slot.Close: %v", err)
				}
			})
		}
	}
}
