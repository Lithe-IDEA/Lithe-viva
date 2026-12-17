//go:build darwin || linux || windows

package capi

import (
	"errors"
	"unsafe"
)

// backend is the only thing the two builds differ in: how the host's single
// call entry reaches Go, and how the host calls a C function pointer a plugin
// handed it. Every rule about UI, scopes, limits, errors and lifecycle lives
// in the shared files, so a plugin is treated the same way either way.
type backend interface {
	Name() string

	// CallPointer is the C-callable entry every declaration goes through.
	CallPointer() uintptr

	// CallTwo invokes a C function pointer with two pointer-sized arguments.
	CallTwo(fn uintptr, a, b uint64) int32

	// CallFour invokes a C function pointer with four pointer-sized arguments.
	CallFour(fn uintptr, a, b, c, d uint64) int32

	// CallFive invokes a C function pointer with five pointer-sized arguments.
	CallFive(fn uintptr, a, b, c, d, e uint64) int32

	// CallSix invokes a C function pointer with six pointer-sized arguments.
	CallSix(fn uintptr, a, b, c, d, e, f uint64) int32

	// CallbackCount is how many process-level callbacks this build created.
	CallbackCount() int64
}

var active backend

// The call entry points are bound once by the backend's init, so the hot path
// does not go through the backend interface on every declaration or callback.
var (
	callPointerFn func() uintptr
	callTwoFn     func(fn uintptr, a, b uint64) int32
	callFiveFn    func(fn uintptr, a, b, c, d, e uint64) int32
	callSixFn     func(fn uintptr, a, b, c, d, e, f uint64) int32
)

func callPointer() uintptr { return callPointerFn() }

func callTwo(fn uintptr, a, b uint64) int32 { return callTwoFn(fn, a, b) }

func callFour(fn uintptr, a, b, c, d uint64) int32 {
	return active.CallFour(fn, a, b, c, d)
}

func callFive(fn uintptr, a, b, c, d, e uint64) int32 {
	return callFiveFn(fn, a, b, c, d, e)
}

func callSix(fn uintptr, a, b, c, d, e, f uint64) int32 {
	return callSixFn(fn, a, b, c, d, e, f)
}

// BackendName reports the call path this build uses: "purego" by default,
// "cgo" when built with -tags capi_cgo.
func BackendName() string {
	if active == nil {
		return "none"
	}
	return active.Name()
}

// CallbackCount is the number of process-level callbacks the build created for
// the host's call entry. It is 1 for purego and 0 for cgo, whose entry is a
// linked trampoline. It never grows with the number of pages or plugins.
func CallbackCount() int64 {
	if active == nil {
		return 0
	}
	return active.CallbackCount()
}

// ABISizes reports sizeof(VivaBoxArgs), sizeof(VivaPlugin), sizeof(VivaStr) and
// sizeof(VivaRedrawArgs) as this build lays them out. The mirrors and their
// compile-time layout assertions are generated in abi_generated.go.
func ABISizes() ([4]uint32, error) {
	if active == nil {
		return [4]uint32{}, errors.New("capi: no backend linked")
	}
	return [4]uint32{
		uint32(unsafe.Sizeof(boxArgsC{})),
		uint32(unsafe.Sizeof(pluginTableC{})),
		uint32(unsafe.Sizeof(strC{})),
		uint32(unsafe.Sizeof(redrawArgsC{})),
	}, nil
}
