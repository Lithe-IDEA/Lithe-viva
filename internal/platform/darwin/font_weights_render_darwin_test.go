//go:build darwin && vivahead && !ios

package darwin

import (
	"bytes"
	"slices"
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/internal/platform"
)

// renderMonoPixels draws one fixed-pitch label through the CPU renderer, so the
// test runs without a Metal device and exercises the same CoreText font lookup the
// Metal path uses.
func renderMonoPixels(t testing.TB, face gfx.MonoFace, value string, weight float32, runs []gfx.TextRun) []byte {
	t.Helper()
	offscreen, err := NewCPUOffscreen(160, 36, 2, Color{Alpha: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer offscreen.Close()
	if err := offscreen.Set(nil, []TextLabel{{
		Value: value, Width: 160, Height: 36, FontSize: 20, Weight: weight, CellWidth: 12,
		Color: platform.Color{Red: 1, Green: 1, Blue: 1, Alpha: 1},
		Mono:  true, MonoFace: face, Runs: runs,
	}}, nil); err != nil {
		t.Fatal(err)
	}
	pixels, _, _, err := offscreen.Render()
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Clone(pixels)
}

// A specified fixed-pitch family draws its regular, medium, semibold and bold faces
// when it has them, each one visibly different from the others.
func TestSpecifiedMonoFamilyDrawsEachNamedWeight(t *testing.T) {
	const family = "Avenir Next"
	if !slices.Contains(FontFamilies(), family) {
		t.Skipf("%s is not installed", family)
	}
	weights := FontWeights(family)
	for _, weight := range []int{400, 500, 600, 700} {
		if !slices.Contains(weights, weight) {
			t.Skipf("%s lists %v, missing %d", family, weights, weight)
		}
	}
	engine := SharedTextEngine()
	t.Cleanup(func() { engine.SetMonoWeights(0, 0) })
	face := gfx.MonoFamily(family)
	rendered := make([][]byte, 0, 4)
	for _, weight := range []int{400, 500, 600, 700} {
		engine.SetMonoWeights(weight, 0)
		rendered = append(rendered, renderMonoPixels(t, face, "Weight", 0, nil))
	}
	for first := range rendered {
		for second := first + 1; second < len(rendered); second++ {
			if bytes.Equal(rendered[first], rendered[second]) {
				t.Errorf("the faces at weights %d and %d drew the same pixels", []int{400, 500, 600, 700}[first], []int{400, 500, 600, 700}[second])
			}
		}
	}
}

// A family without a medium or semibold face falls back to the nearest installed
// weight instead of failing or turning medium into bold.
func TestSpecifiedMonoFamilyMissingFacesFallBackSafely(t *testing.T) {
	const family = "Menlo"
	if !slices.Contains(FontFamilies(), family) {
		t.Skipf("%s is not installed", family)
	}
	weights := FontWeights(family)
	if slices.Contains(weights, 500) || slices.Contains(weights, 600) {
		t.Skipf("%s ships %v; this test needs a family without medium or semibold", family, weights)
	}
	engine := SharedTextEngine()
	t.Cleanup(func() { engine.SetMonoWeights(0, 0) })
	face := gfx.MonoFamily(family)
	engine.SetMonoWeights(400, 700)
	regular := renderMonoPixels(t, face, "Weight", 0, nil)
	engine.SetMonoWeights(700, 700)
	bold := renderMonoPixels(t, face, "Weight", 0, nil)
	if bytes.Equal(regular, bold) {
		t.Fatal("Menlo's regular and bold drew the same pixels")
	}
	engine.SetMonoWeights(500, 700)
	if medium := renderMonoPixels(t, face, "Weight", 0, nil); !bytes.Equal(medium, regular) {
		t.Error("a family without medium drew medium text in a face other than regular")
	}
	engine.SetMonoWeights(600, 700)
	if semibold := renderMonoPixels(t, face, "Weight", 0, nil); !bytes.Equal(semibold, bold) {
		t.Error("a family without semibold did not fall back to its nearest heavier face")
	}
}

// The bold runs of a grid line use the chosen bold weight, not the main weight.
func TestMonoBoldRunsFollowTheBoldWeight(t *testing.T) {
	const family = "Avenir Next"
	if !slices.Contains(FontFamilies(), family) {
		t.Skipf("%s is not installed", family)
	}
	weights := FontWeights(family)
	if !slices.Contains(weights, 700) || !slices.Contains(weights, 800) {
		t.Skipf("%s lists %v, need its bold and heavier faces", family, weights)
	}
	engine := SharedTextEngine()
	t.Cleanup(func() { engine.SetMonoWeights(0, 0) })
	face := gfx.MonoFamily(family)
	white := gfx.Color{Red: 1, Green: 1, Blue: 1, Alpha: 1}
	runs := []gfx.TextRun{{Column: 0, Bytes: 2, Cells: 2, Weight: gfx.WeightBold, Color: white}}
	engine.SetMonoWeights(400, 700)
	bold := renderMonoPixels(t, face, "AB", 0, runs)
	regular := renderMonoPixels(t, face, "AB", 0, []gfx.TextRun{{Column: 0, Bytes: 2, Cells: 2, Weight: 0, Color: white}})
	if bytes.Equal(bold, regular) {
		t.Fatal("a bold run and a regular run drew the same pixels")
	}
	engine.SetMonoWeights(400, 800)
	heavy := renderMonoPixels(t, face, "AB", 0, runs)
	if bytes.Equal(bold, heavy) {
		t.Fatal("a bold run drew the same pixels with bold and extra-bold weights")
	}
}

// The Metal renderer retains a label's texture while its config matches: a
// fixed-pitch label redraws when its MonoFontGeneration moves even though the
// text, box and FontGeneration stay the same.
func TestAFixedPitchLabelIsDrawnAgainWhenTheMonoWeightChanges(t *testing.T) {
	const family = "Menlo"
	if !slices.Contains(FontFamilies(), family) || !slices.Contains(FontWeights(family), 700) {
		t.Skipf("%s with a bold face is not installed", family)
	}
	engine := SharedTextEngine()
	engine.SetMonoWeights(0, 0)
	t.Cleanup(func() { engine.SetMonoWeights(0, 0) })
	offscreen, err := NewOffscreen(240, 40, 2, Color{Alpha: 1})
	if err != nil {
		t.Skipf("no Metal device: %v", err)
	}
	defer offscreen.Close()
	label := platform.TextLabel{
		Value: "ls -la --color", X: 4, Y: 4, Width: 220, Height: 28, FontSize: 16,
		Color: platform.Color{Red: 1, Green: 1, Blue: 1, Alpha: 1},
		Mono:  true, MonoFace: gfx.MonoFamily(family), MonoFontGeneration: engine.FontGeneration(),
	}
	render := func() []byte {
		if err := offscreen.Set(nil, []platform.TextLabel{label}, nil); err != nil {
			t.Fatal(err)
		}
		pixels, _, _, err := offscreen.Render()
		if err != nil {
			t.Fatal(err)
		}
		return bytes.Clone(pixels)
	}
	before := render()
	engine.SetMonoWeights(700, 700)
	label.MonoFontGeneration = engine.FontGeneration()
	if after := render(); bytes.Equal(before, after) {
		t.Fatal("changing the fixed-pitch weight left the label's old texture on screen")
	}
}
