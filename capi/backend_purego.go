//go:build (darwin || linux || windows) && !capi_cgo

package capi

import (
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego"
)

// The default build. viva.h has one call entry, so purego needs exactly one
// process-level callback for every declaration of every plugin in every page,
// and no C is compiled or linked into the host at all.
type puregoBackend struct{}

var pure struct {
	once  sync.Once
	call  uintptr
	count atomic.Int64
}

func initPurego() {
	pure.once.Do(func() {
		pure.call = purego.NewCallback(pureDispatch)
		pure.count.Store(1)
	})
}

func (puregoBackend) Name() string { return "purego" }

func (puregoBackend) CallPointer() uintptr {
	initPurego()
	return pure.call
}

func (puregoBackend) CallTwo(fn uintptr, a, b uint64) int32 {
	r1, _, _ := purego.SyscallN(fn, uintptr(a), uintptr(b))
	return int32(r1)
}

func (puregoBackend) CallFour(fn uintptr, a, b, c, d uint64) int32 {
	r1, _, _ := purego.SyscallN(fn, uintptr(a), uintptr(b), uintptr(c), uintptr(d))
	return int32(r1)
}

func (puregoBackend) CallFive(fn uintptr, a, b, c, d, e uint64) int32 {
	r1, _, _ := purego.SyscallN(fn, uintptr(a), uintptr(b), uintptr(c), uintptr(d), uintptr(e))
	return int32(r1)
}

func (puregoBackend) CallSix(fn uintptr, a, b, c, d, e, f uint64) int32 {
	r1, _, _ := purego.SyscallN(fn, uintptr(a), uintptr(b), uintptr(c), uintptr(d), uintptr(e), uintptr(f))
	return int32(r1)
}

func (puregoBackend) CallbackCount() int64 {
	initPurego()
	return pure.count.Load()
}

func init() {
	active = puregoBackend{}
	callPointerFn = puregoBackend{}.CallPointer
	callTwoFn = puregoBackend{}.CallTwo
	callFiveFn = puregoBackend{}.CallFive
	callSixFn = puregoBackend{}.CallSix
}
