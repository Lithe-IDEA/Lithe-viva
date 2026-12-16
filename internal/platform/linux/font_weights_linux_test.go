//go:build !android

package linux

import (
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
)

const linuxWeightSample = "The quick brown fox jumps over 0123"

func aLinuxFamilyWithWeights(t *testing.T) (string, []int) {
	t.Helper()
	families := FontFamilies()
	candidates := []string{"Inter", "Noto Sans", "DejaVu Sans", "Liberation Sans", "Ubuntu", "Ubuntu Sans", "Cantarell", "Cantarell VF", "FreeSans", "Roboto"}
	for _, name := range candidates {
		if slices.Contains(families, name) {
			if weights := FontWeights(name); len(weights) > 1 {
				return name, weights
			}
		}
	}
	for index, name := range families {
		if index >= 64 {
			break
		}
		if weights := FontWeights(name); len(weights) > 1 {
			return name, weights
		}
	}
	t.Skip("no installed family reports several weights here")
	return "", nil
}

// The weight bands and the application's choices match Windows and macOS, so
// the same settings draw the same faces on every desktop.
func TestChosenWeightBands(t *testing.T) {
	for _, test := range []struct {
		weight      float32
		main, bold  int32
		want        int32
		description string
	}{
		{-0.4, 0, 0, 300, "light"},
		{0, 0, 0, 400, "regular"},
		{0.15, 0, 0, 500, "medium"},
		{0.23, 0, 0, 600, "semibold"},
		{0.4, 0, 0, 700, "bold"},
		{0, 500, 800, 500, "regular uses main"},
		{0.15, 500, 800, 500, "medium uses main"},
		{0.23, 500, 800, 800, "semibold uses bold"},
		{0.4, 500, 800, 800, "bold uses bold"},
		{0.4, 500, 0, 700, "no bold choice keeps bold"},
		{0, 0, 800, 400, "no main choice keeps regular"},
	} {
		if got := chosenWeight(test.weight, test.main, test.bold); got != test.want {
			t.Errorf("%s: chosenWeight(%v, %d, %d) = %d, want %d", test.description, test.weight, test.main, test.bold, got, test.want)
		}
	}
	for _, test := range []struct {
		weight int32
		want   int
	}{
		{0, 100}, {40, 200}, {50, 300}, {55, 350}, {75, 400}, {80, 400},
		{100, 500}, {180, 600}, {200, 700}, {205, 800}, {210, 900}, {215, 950},
	} {
		if got := dwriteWeightFromFontconfig(test.weight); got != test.want {
			t.Errorf("fontconfig weight %d = DWRITE %d, want %d", test.weight, got, test.want)
		}
	}
}

func TestFontWeightsListsTheFamiliesOwnWeights(t *testing.T) {
	family, weights := aLinuxFamilyWithWeights(t)
	for index, weight := range weights {
		if weight <= 0 || weight > 999 || index > 0 && weights[index-1] >= weight {
			t.Fatalf("%s lists %v, not ascending weights", family, weights)
		}
	}
	if got := FontWeights("No such family, certainly not installed"); len(got) != 0 {
		t.Fatalf("a missing family lists %v", got)
	}
	if got := FontWeights(""); len(got) != 0 {
		t.Fatalf("an empty family lists %v", got)
	}
}

func TestTheInterfaceWeightsShapeTheTextOnLinux(t *testing.T) {
	engine := newTestEngine(t)
	engine.SetFontFamily("")
	engine.SetFontWeights(0, 0)
	engine.SetMonoWeights(0, 0)
	t.Cleanup(func() {
		engine.SetFontFamily("")
		engine.SetFontWeights(0, 0)
		engine.SetMonoWeights(0, 0)
	})
	family, weights := aLinuxFamilyWithWeights(t)
	engine.SetFontFamily(family)
	base := engine.Width(linuxWeightSample, 14, gfx.WeightRegular)
	if base <= 0 {
		t.Skipf("%s measures %v", family, base)
	}
	chosen := 0
	for index := len(weights) - 1; index >= 0; index-- {
		weight := weights[index]
		if weight == 400 {
			continue
		}
		engine.SetFontWeights(weight, 0)
		if engine.Width(linuxWeightSample, 14, gfx.WeightRegular) != base {
			chosen = weight
			break
		}
	}
	engine.SetFontWeights(0, 0)
	if chosen == 0 {
		t.Skipf("no installed weight of %s changes the text's advance: %v", family, weights)
	}
	generation := engine.FontGeneration()
	engine.SetFontWeights(chosen, 0)
	if got := engine.Width(linuxWeightSample, 14, gfx.WeightRegular); got == base {
		t.Fatalf("main weight %d left regular text at %v", chosen, got)
	}
	if regular, medium := engine.Width(linuxWeightSample, 14, gfx.WeightRegular), engine.Width(linuxWeightSample, 14, gfx.WeightMedium); regular != medium {
		t.Fatalf("with main weight %d, regular is %v wide and medium %v", chosen, regular, medium)
	}
	if engine.FontGeneration() == generation {
		t.Fatal("changing the interface weights did not move the generation")
	}
	engine.SetFontWeights(0, 0)
	if got := engine.Width(linuxWeightSample, 14, gfx.WeightRegular); got != base {
		t.Fatalf("restoring the interface weights leaves regular text at %v, want %v", got, base)
	}

	cellBefore := engine.MonoCell(14, gfx.MonoFamily(family))
	interfaceWidth := engine.Width(linuxWeightSample, 14, gfx.WeightRegular)
	monoChosen := 0
	for index := len(weights) - 1; index >= 0; index-- {
		weight := weights[index]
		if weight == 400 {
			continue
		}
		engine.SetMonoWeights(weight, 0)
		if engine.MonoCell(14, gfx.MonoFamily(family)).Advance != cellBefore.Advance {
			monoChosen = weight
			break
		}
	}
	engine.SetMonoWeights(0, 0)
	if monoChosen == 0 {
		t.Skipf("no installed weight of %s changes its fixed-pitch cell: %v", family, weights)
	}
	engine.SetMonoWeights(monoChosen, 0)
	if got := engine.Width(linuxWeightSample, 14, gfx.WeightRegular); got != interfaceWidth {
		t.Fatalf("fixed-pitch weight %d moved interface text from %v to %v", monoChosen, interfaceWidth, got)
	}
	if got := engine.MonoCell(14, gfx.MonoFamily(family)); got.Advance == cellBefore.Advance {
		t.Fatalf("fixed-pitch weight %d left the cell at %v", monoChosen, cellBefore.Advance)
	}
	engine.SetMonoWeights(0, 0)
	if got := engine.MonoCell(14, gfx.MonoFamily(family)); got.Advance != cellBefore.Advance {
		t.Fatalf("restoring the fixed-pitch weights left the cell at %v, want %v", got.Advance, cellBefore.Advance)
	}
}

func TestTheWeightChangesMoveTheGenerationOnceOnLinux(t *testing.T) {
	engine := newTestEngine(t)
	engine.SetFontWeights(0, 0)
	engine.SetMonoWeights(0, 0)
	t.Cleanup(func() {
		engine.SetFontWeights(0, 0)
		engine.SetMonoWeights(0, 0)
	})
	generation := engine.FontGeneration()
	engine.SetFontWeights(0, 0)
	if got := engine.FontGeneration(); got != generation {
		t.Fatalf("naming zero weights moved the generation %d -> %d", generation, got)
	}
	engine.SetFontWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("changing interface weights moved the generation %d -> %d, want %d", generation, got, generation+1)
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
		t.Fatalf("changing mono weights moved the generation %d -> %d, want %d", generation, got, generation+1)
	}
	engine.SetMonoWeights(500, 700)
	if got := engine.FontGeneration(); got != generation+1 {
		t.Fatalf("naming the same mono weights moved the generation to %d", got)
	}
}
