//go:build !android

package linux

import (
	"sort"
	"strings"
	"unsafe"

	"github.com/ebitengine/purego"
)

// FontWeights lists the weights family is installed with, ascending, as
// DWRITE_FONT_WEIGHT values (300 Light, 400 Regular, 500 Medium, 600 Semibold,
// 700 Bold, 800 ExtraBold, 900 Black …): the choices SetInterfaceFont and
// SetMonospaceFontWeights take. A family fontconfig does not have lists none.
func FontWeights(family string) []int {
	family = strings.TrimSpace(family)
	if family == "" {
		return nil
	}
	fontConfigMu.RLock()
	defer fontConfigMu.RUnlock()
	library, err := purego.Dlopen("libfontconfig.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil
	}
	var (
		patternCreate     func() uintptr
		patternDestroy    func(uintptr)
		objectSetCreate   func() uintptr
		objectSetDestroy  func(uintptr)
		objectSetAdd      func(set uintptr, object *byte) int32
		fontList          func(config, pattern, set uintptr) *fcFontSet
		fontSetDestroy    func(*fcFontSet)
		patternGetString  func(pattern uintptr, object *byte, index int32, value **byte) int32
		patternGetInteger func(pattern uintptr, object *byte, index int32, value *int32) int32
	)
	purego.RegisterLibFunc(&patternCreate, library, "FcPatternCreate")
	purego.RegisterLibFunc(&patternDestroy, library, "FcPatternDestroy")
	purego.RegisterLibFunc(&objectSetCreate, library, "FcObjectSetCreate")
	purego.RegisterLibFunc(&objectSetDestroy, library, "FcObjectSetDestroy")
	purego.RegisterLibFunc(&objectSetAdd, library, "FcObjectSetAdd")
	purego.RegisterLibFunc(&fontList, library, "FcFontList")
	purego.RegisterLibFunc(&fontSetDestroy, library, "FcFontSetDestroy")
	purego.RegisterLibFunc(&patternGetString, library, "FcPatternGetString")
	purego.RegisterLibFunc(&patternGetInteger, library, "FcPatternGetInteger")

	familyKey, weightKey := []byte("family\x00"), []byte("weight\x00")
	pattern := patternCreate()
	set := objectSetCreate()
	if pattern == 0 || set == 0 {
		if pattern != 0 {
			patternDestroy(pattern)
		}
		if set != 0 {
			objectSetDestroy(set)
		}
		return nil
	}
	defer patternDestroy(pattern)
	defer objectSetDestroy(set)
	if objectSetAdd(set, &familyKey[0]) == 0 || objectSetAdd(set, &weightKey[0]) == 0 {
		return nil
	}
	fonts := fontList(0, pattern, set)
	if fonts == nil {
		return nil
	}
	defer fontSetDestroy(fonts)

	seen := make(map[int]bool)
	for index := int32(0); index < fonts.count; index++ {
		font := *(*uintptr)(unsafe.Add(fonts.fonts, uintptr(index)*unsafe.Sizeof(uintptr(0))))
		if font == 0 {
			continue
		}
		matched := false
		for nameIndex := int32(0); nameIndex < 16; nameIndex++ {
			var value *byte
			if patternGetString(font, &familyKey[0], nameIndex, &value) != 0 || value == nil {
				break
			}
			if strings.EqualFold(cStringAt(value), family) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		var weight int32
		if patternGetInteger(font, &weightKey[0], 0, &weight) != 0 {
			continue
		}
		seen[dwriteWeightFromFontconfig(weight)] = true
	}
	if len(seen) == 0 {
		return nil
	}
	weights := make([]int, 0, len(seen))
	for weight := range seen {
		weights = append(weights, weight)
	}
	sort.Ints(weights)
	return weights
}

// dwriteWeightFromFontconfig maps fontconfig's FC_WEIGHT scale (0 Thin … 210
// Black) to the DWRITE_FONT_WEIGHT values the settings name.
func dwriteWeightFromFontconfig(weight int32) int {
	switch {
	case weight <= 0:
		return 100 // Thin
	case weight <= 40:
		return 200 // ExtraLight / UltraLight
	case weight <= 50:
		return 300 // Light
	case weight <= 55:
		return 350 // DemiLight / SemiLight
	case weight <= 80:
		return 400 // Book / Regular
	case weight <= 100:
		return 500 // Medium
	case weight <= 180:
		return 600 // DemiBold / Semibold
	case weight <= 200:
		return 700 // Bold
	case weight <= 205:
		return 800 // ExtraBold
	case weight <= 210:
		return 900 // Black
	default:
		return 950 // ExtraBlack
	}
}
