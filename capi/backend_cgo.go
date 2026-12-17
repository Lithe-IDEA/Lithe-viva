//go:build capi_cgo && (darwin || linux || windows)

package capi

import "github.com/vivaui/viva/capi/internal/cgoabi"

// The opt-in build: -tags capi_cgo compiles the host's call entry as an
// exported C function instead of a purego callback. The plugin sees the same
// viva.h and the same behaviour; only the way C reaches Go differs.
type cgoBackend struct{}

func (cgoBackend) Name() string { return "cgo" }

func (cgoBackend) CallPointer() uintptr { return cgoabi.CallPointer() }

func (cgoBackend) CallTwo(fn uintptr, a, b uint64) int32 { return cgoabi.CallTwo(fn, a, b) }

func (cgoBackend) CallFour(fn uintptr, a, b, c, d uint64) int32 {
	return cgoabi.CallFour(fn, a, b, c, d)
}

func (cgoBackend) CallFive(fn uintptr, a, b, c, d, e uint64) int32 {
	return cgoabi.CallFive(fn, a, b, c, d, e)
}

func (cgoBackend) CallSix(fn uintptr, a, b, c, d, e, f uint64) int32 {
	return cgoabi.CallSix(fn, a, b, c, d, e, f)
}

// CallbackCount is 0: the entry is a linked C function, not a Go callback
// created at run time.
func (cgoBackend) CallbackCount() int64 { return 0 }

func init() {
	cgoabi.Dispatch = dispatch
	active = cgoBackend{}
	callPointerFn = cgoBackend{}.CallPointer
	callTwoFn = cgoBackend{}.CallTwo
	callFiveFn = cgoBackend{}.CallFive
	callSixFn = cgoBackend{}.CallSix
}
