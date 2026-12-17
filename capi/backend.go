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

	// CallSix invokes a C function pointer with six pointer-sized arguments.
	CallSix(fn uintptr, a, b, c, d, e, f uint64) int32

	// CallbackCount is how many process-level callbacks this build created.
	CallbackCount() int64
}

var active backend

func callPointer() uintptr { return active.CallPointer() }

func callTwo(fn uintptr, a, b uint64) int32 { return active.CallTwo(fn, a, b) }

func callSix(fn uintptr, a, b, c, d, e, f uint64) int32 {
	return active.CallSix(fn, a, b, c, d, e, f)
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

// Go mirrors of the contract structs. Their sizes are what the header asserts
// in C, and TestABISizes checks the two agree.
type boxArgsC struct {
	Size     uint32
	Key      uint32
	Grow     float32
	Gap      float32
	Children uintptr
	User     uintptr
}

type pluginTableC struct {
	Major, Minor, Size, Reserved uint32
	Features                     uint64
	Draw, Stop, Destroy          uintptr
}

type strC struct {
	Data     uintptr
	Len      uint32
	Reserved uint32
}

type redrawArgsC struct {
	Size       uint32
	Reserved   uint32
	Owner      uint64
	Generation uint64
}

// ABISizes reports sizeof(VivaBoxArgs), sizeof(VivaPlugin), sizeof(VivaStr) and
// sizeof(VivaRedrawArgs) as this build lays them out.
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
