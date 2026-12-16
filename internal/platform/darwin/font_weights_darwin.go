//go:build darwin && !ios

package darwin

/*
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"strconv"
	"strings"
	"unsafe"
)

// FontWeights lists the weights family is installed with, ascending, as
// DWRITE_FONT_WEIGHT values (300 Light, 400 Regular, 500 Medium, 600 Semibold,
// 700 Bold, 800 ExtraBold, 900 Black …): the choices SetInterfaceFont and
// SetMonospaceFontWeights take. A family the system does not have lists none.
func FontWeights(family string) []int {
	name := C.CString(family)
	defer C.free(unsafe.Pointer(name))
	list := C.viva_list_font_weights(name)
	if list == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(list))
	value := C.GoString(list)
	if value == "" {
		return nil
	}
	lines := strings.Split(value, "\n")
	weights := make([]int, 0, len(lines))
	for _, line := range lines {
		weight, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		if weight > 0 && weight < 1000 && (len(weights) == 0 || weights[len(weights)-1] != weight) {
			weights = append(weights, weight)
		}
	}
	return weights
}
