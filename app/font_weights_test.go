package app

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/internal/frametrace"
)

func aFamilyWithSeveralWeights(t *testing.T) (string, []int) {
	t.Helper()
	families := FontFamilies()
	for _, name := range []string{"Helvetica Neue", "Avenir Next", "Segoe UI", "DejaVu Sans", "Liberation Sans", "Noto Sans", "Ubuntu", "Cantarell"} {
		if !slices.Contains(families, name) {
			continue
		}
		if weights := FontWeights(name); len(weights) > 1 {
			return name, weights
		}
	}
	t.Skip("no installed family reports several weights here")
	return "", nil
}

func TestThePlatformReportsAFamilysWeights(t *testing.T) {
	family, weights := aFamilyWithSeveralWeights(t)
	for index, weight := range weights {
		if weight <= 0 || weight > 999 || index > 0 && weights[index-1] >= weight {
			t.Fatalf("%s reports %v, not ascending weights", family, weights)
		}
	}
	if got := FontWeights("No such family, certainly not installed"); len(got) != 0 {
		t.Fatalf("a missing family reports %v", got)
	}
}

func TestTheInterfaceAndFixedPitchWeightsAreChosenApart(t *testing.T) {
	engine := interfaceEngine(t)
	t.Cleanup(func() {
		SetInterfaceFont("", 0, 0)
		SetMonospaceFontWeights(0, 0)
	})
	family, weights := aFamilyWithSeveralWeights(t)
	other := 0
	for index := len(weights) - 1; index >= 0; index-- {
		if weights[index] != 400 && weights[index] != 700 {
			other = weights[index]
			break
		}
	}
	if other == 0 {
		t.Skipf("%s reports only regular and bold: %v", family, weights)
	}
	if !SetInterfaceFont(family, 400, 0) {
		t.Fatal("the engine refuses an interface family it listed")
	}
	bold := engine.Width(interfaceFontSample, 14, gfx.WeightBold)
	if !SetInterfaceFont(family, 400, other) {
		t.Fatal("the engine cannot choose the interface weights")
	}
	if got := engine.Width(interfaceFontSample, 14, gfx.WeightBold); got == bold {
		t.Fatalf("bold text measures %v at both weight 700 and %d: the chosen weight was not used", bold, other)
	}
	SetInterfaceFont(family, 400, 0)
	mono, ok := engine.(gfx.MonoCellEngine)
	if !ok {
		t.Skip("the engine cannot measure fixed-pitch cells")
	}
	face := gfx.MonoFamily(family)
	cell := mono.MonoCell(14, face)
	if cell.Advance <= 0 {
		t.Skip("the engine cannot measure the family's fixed-pitch cell")
	}
	chosen := 0
	for _, weight := range weights {
		if weight == 400 {
			continue
		}
		if !SetMonospaceFontWeights(weight, 0) {
			t.Fatal("the engine cannot choose the fixed-pitch weights")
		}
		if mono.MonoCell(14, face).Advance != cell.Advance {
			chosen = weight
			break
		}
	}
	if chosen == 0 {
		t.Skipf("no weight of %s changes the fixed-pitch cell: %v", family, weights)
	}
	SetInterfaceFont(family, 400, 0)
	ui := engine.Width(interfaceFontSample, 14, gfx.WeightRegular)
	if !SetMonospaceFontWeights(chosen, 0) {
		t.Fatal("the engine cannot choose the fixed-pitch weights")
	}
	if got := engine.Width(interfaceFontSample, 14, gfx.WeightRegular); got != ui {
		t.Fatalf("choosing fixed-pitch weight %d moved interface text from %v to %v", chosen, ui, got)
	}
	if got := mono.MonoCell(14, face); got.Advance == cell.Advance {
		t.Fatalf("the fixed-pitch cell stayed %v at weight %d", cell.Advance, chosen)
	}
	if !SetMonospaceFontWeights(0, 0) {
		t.Fatal("the engine refuses the default fixed-pitch weights")
	}
	if got := mono.MonoCell(14, face); got.Advance != cell.Advance {
		t.Fatalf("restoring the fixed-pitch weights left the cell at %v, not %v", got.Advance, cell.Advance)
	}
}

// A fixed-pitch label carries the fixed-pitch generation apart from FontGeneration,
// and a change to the fixed-pitch weights makes the painter send it again with a
// generation the renderers can compare.
func TestAFixedPitchWeightChangeSendsTheFixedPitchTextAgain(t *testing.T) {
	engine := interfaceEngine(t)
	t.Cleanup(func() {
		SetInterfaceFont("", 0, 0)
		SetMonospaceFontWeights(0, 0)
	})
	family, weights := aFamilyWithSeveralWeights(t)
	chosen := 0
	for _, weight := range weights {
		if weight != 400 && weight != 700 {
			chosen = weight
			break
		}
	}
	if chosen == 0 {
		t.Skipf("%s reports only regular and bold: %v", family, weights)
	}
	SetInterfaceFont(family, 400, 0)
	SetMonospaceFontWeights(0, 0)
	canvas := &gfx.Canvas{}
	canvas.SetTextEngine(engine)
	config := Config{Width: 240, Height: 80, Paint: func(canvas *gfx.Canvas, _ gfx.Size) {
		canvas.Label("Settings", gfx.Rect{X: 8, Y: 8, Width: 200, Height: 20}, gfx.TextStyle{Size: 14})
		canvas.Label("ls -la", gfx.Rect{X: 8, Y: 40, Width: 200, Height: 20}, gfx.TextStyle{Size: 14, Mono: true, MonoFace: gfx.MonoFamily(family)})
	}}
	painter, err := newPainter(canvas, &config)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := painter.repaint(frametrace.Invalidate); err != nil {
		t.Fatal(err)
	}
	if len(painter.frame.Labels()) != 2 {
		t.Fatalf("labels = %+v", painter.frame.Labels())
	}
	before := painter.frame.Labels()
	beforeInterface, beforeMono := before[0].FontGeneration, before[1].MonoFontGeneration
	if beforeInterface == 0 || before[0].MonoFontGeneration != 0 {
		t.Fatalf("interface label carries interface generation %d and fixed-pitch generation %d", beforeInterface, before[0].MonoFontGeneration)
	}
	if before[1].FontGeneration != 0 || beforeMono == 0 {
		t.Fatalf("fixed-pitch label carries interface generation %d and fixed-pitch generation %d", before[1].FontGeneration, beforeMono)
	}
	generationBefore := canvas.FontGeneration()
	if !SetMonospaceFontWeights(chosen, 0) {
		t.Fatal("the engine cannot choose the fixed-pitch weights")
	}
	generationAfter := canvas.FontGeneration()
	if generationAfter == generationBefore {
		t.Fatalf("engine generation stayed %d after choosing fixed-pitch weight %d", generationBefore, chosen)
	}
	frame, err := painter.repaint(frametrace.Invalidate)
	if err != nil {
		t.Fatal(err)
	}
	if frame.TextLabels == nil {
		t.Fatal("the fixed-pitch weight changed and the text was not sent to the renderer again")
	}
	after := painter.frame.Labels()
	if after[0].FontGeneration != generationAfter || after[0].MonoFontGeneration != 0 {
		t.Fatalf("interface label carries interface generation %d (want %d) and fixed-pitch generation %d", after[0].FontGeneration, generationAfter, after[0].MonoFontGeneration)
	}
	if after[1].FontGeneration != 0 || after[1].MonoFontGeneration != generationAfter || after[1].MonoFontGeneration == beforeMono {
		t.Fatalf("fixed-pitch label generation did not move: interface %d fixed-pitch %d -> %d (want %d)", after[1].FontGeneration, beforeMono, after[1].MonoFontGeneration, generationAfter)
	}
}
