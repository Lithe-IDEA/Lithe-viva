//go:build darwin && !ios

package darwin

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

// A family's weights are what the settings page offers: the weights it is installed
// with, ascending and without repeats, and none for a family the system does not have.
func TestFontWeightsListsTheFamiliesOwnWeights(t *testing.T) {
	weights := FontWeights("Menlo")
	if len(weights) < 2 {
		t.Fatalf("Menlo lists %v, fewer weights than it ships", weights)
	}
	for index, weight := range weights {
		if weight <= 0 || weight > 999 {
			t.Errorf("weight %d is outside the font weight range", weight)
		}
		if index > 0 && weights[index-1] >= weight {
			t.Errorf("weights are not strictly ascending: %v", weights)
		}
	}
	if !slices.Contains(weights, 400) || !slices.Contains(weights, 700) {
		t.Errorf("Menlo lists %v, want its regular and bold weights", weights)
	}
	if got := FontWeights("No such family, certainly not installed"); len(got) != 0 {
		t.Errorf("a missing family lists %v", got)
	}
	if got := FontWeights(""); len(got) != 0 {
		t.Errorf("an empty family lists %v", got)
	}
}

// The weights reach the shaped text: the bold band moves to the weight named, the
// main band to its own, and taking them away restores the platform's faces.
func TestTheInterfaceWeightsShapeTheText(t *testing.T) {
	engine := SharedTextEngine()
	engine.SetFontFamily("")
	engine.SetFontWeights(0, 0)
	t.Cleanup(func() {
		engine.SetFontWeights(0, 0)
		engine.SetMonoWeights(0, 0)
		engine.SetFontFamily("")
	})
	const family = "Helvetica Neue"
	if !slices.Contains(FontFamilies(), family) {
		t.Skipf("%s is not installed", family)
	}
	engine.SetFontFamily(family)
	const text = "The quick brown fox jumps over 0123"
	width := func(weight float32) float32 { return engine.Width(text, 14, weight) }
	engine.SetFontWeights(0, 0)
	regular, medium, bold := width(gfx.WeightRegular), width(gfx.WeightMedium), width(gfx.WeightBold)
	if !(regular < medium && medium < bold) {
		t.Fatalf("%s measures %v regular, %v medium, %v bold before choosing weights", family, regular, medium, bold)
	}
	weights := FontWeights(family)
	heavy := 0
	for index := len(weights) - 1; index >= 0; index-- {
		if weights[index] != 700 {
			heavy = weights[index]
			break
		}
	}
	if heavy == 0 {
		t.Skipf("%s lists no weight other than bold: %v", family, weights)
	}
	engine.SetFontWeights(400, heavy)
	if got := width(gfx.WeightBold); got == bold {
		t.Fatalf("bold text is %.3f wide whether its weight is 700 or %d", bold, heavy)
	}
	if got := width(gfx.WeightRegular); got != regular {
		t.Fatalf("naming the regular weight again changed the main text: %.3f to %.3f", regular, got)
	}
	if got := width(gfx.WeightMedium); got != regular {
		t.Fatalf("medium text is drawn at %.3f, not the main weight's %.3f", got, regular)
	}
	engine.SetFontWeights(500, 700)
	if got := width(gfx.WeightRegular); got != medium {
		t.Fatalf("naming medium as main draws regular text at %.3f, want %.3f", got, medium)
	}
	if got := width(gfx.WeightMedium); got != medium {
		t.Fatalf("naming medium as main draws medium text at %.3f, want %.3f", got, medium)
	}
	if got := width(gfx.WeightBold); got != bold {
		t.Fatalf("naming bold again changed the bold text: %.3f to %.3f", bold, got)
	}
	engine.SetFontWeights(500, 700)
	if got := width(gfx.WeightRegular); got != medium {
		t.Fatalf("shaping after naming the same weights again changed the width to %.3f", got)
	}
	engine.SetFontWeights(0, 0)
	if got := width(gfx.WeightRegular); got != regular {
		t.Fatalf("taking the weights away left regular text at %.3f, want %.3f", got, regular)
	}
	if got := width(gfx.WeightBold); got != bold {
		t.Fatalf("taking the weights away left bold text at %.3f, want %.3f", got, bold)
	}
}

// Changes to the weights move the generation once per change and not for a repeated
// call, so cached labels and cells are redrawn.
func TestTheWeightChangesMoveTheGenerationOnce(t *testing.T) {
	engine := SharedTextEngine()
	engine.SetFontWeights(0, 0)
	engine.SetMonoWeights(0, 0)
	t.Cleanup(func() {
		engine.SetFontWeights(0, 0)
		engine.SetMonoWeights(0, 0)
	})
	generation := engine.FontGeneration()
	engine.SetFontWeights(0, 0)
	if got := engine.FontGeneration(); got != generation {
		t.Fatalf("naming the zero weights moved the generation %d -> %d", generation, got)
	}
	engine.SetFontWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("changing the interface weights moved the generation %d -> %d, want %d", generation, got, generation+1)
	}
	engine.SetFontWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("naming the same interface weights moved the generation to %d", got)
	}
	generation = engine.FontGeneration()
	engine.SetMonoWeights(0, 0)
	if got := engine.FontGeneration(); got != generation {
		t.Fatalf("naming zero mono weights moved the generation %d -> %d", generation, got)
	}
	engine.SetMonoWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("changing the mono weights moved the generation %d -> %d, want %d", generation, got, generation+1)
	}
	engine.SetMonoWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("naming the same mono weights moved the generation to %d", got)
	}
}

// The fixed-pitch weights are the terminal's own: the cell it is laid out on is
// measured in the weight it draws with, the interface's text does not move, and
// taking the mono weights away restores the cell.
func TestTheMonoWeightsChooseTheCellAndStayIndependent(t *testing.T) {
	engine := SharedTextEngine()
	engine.SetFontWeights(0, 0)
	engine.SetMonoWeights(0, 0)
	engine.SetFontFamily("")
	t.Cleanup(func() {
		engine.SetFontWeights(0, 0)
		engine.SetMonoWeights(0, 0)
		engine.SetFontFamily("")
	})
	const family = "Helvetica Neue"
	if !slices.Contains(FontFamilies(), family) {
		t.Skipf("%s is not installed", family)
	}
	face := gfx.MonoFamily(family)
	engine.SetMonoWeights(0, 0)
	regular := engine.MonoCell(14, face)
	engine.SetFontFamily(family)
	const uiText = "The quick brown fox jumps over 0123"
	ui := engine.Width(uiText, 14, gfx.WeightRegular)
	chosen := 0
	for _, weight := range FontWeights(family) {
		if weight == 400 {
			continue
		}
		engine.SetMonoWeights(weight, 0)
		if engine.MonoCell(14, face).Advance != regular.Advance {
			chosen = weight
			break
		}
	}
	engine.SetMonoWeights(0, 0)
	if chosen == 0 {
		t.Skipf("no installed weight of %s changes the cell from regular", family)
	}
	generation := engine.FontGeneration()
	engine.SetMonoWeights(chosen, 0)
	if engine.FontGeneration() != generation+1 {
		t.Fatalf("changing the mono weight moved the generation to %d, want %d", engine.FontGeneration(), generation+1)
	}
	chosenCell := engine.MonoCell(14, face)
	if chosenCell.Advance == regular.Advance {
		t.Fatalf("the cell is %.3f wide at both regular and weight %d", regular.Advance, chosen)
	}
	if got := engine.Width(uiText, 14, gfx.WeightRegular); got != ui {
		t.Fatalf("the mono weights moved the interface text: %.3f to %.3f", ui, got)
	}
	engine.SetFontWeights(700, 700)
	if got := engine.MonoCell(14, face); got.Advance != chosenCell.Advance {
		t.Fatalf("the interface weights moved the fixed-pitch cell from %.3f to %.3f", chosenCell.Advance, got.Advance)
	}
	engine.SetFontWeights(0, 0)
	engine.SetMonoWeights(0, 0)
	if again := engine.MonoCell(14, face); again.Advance != regular.Advance {
		t.Fatalf("taking the mono weights away left the cell at %.3f, not %.3f", again.Advance, regular.Advance)
	}
}
