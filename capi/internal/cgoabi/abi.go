//go:build capi_cgo && (darwin || linux || windows)

// Package cgoabi is the cgo trampoline for the experimental C ABI: one
// exported entry that C plugins call for every declaration, and two helpers
// that call a plugin's C function pointers.
//
// It is a package of its own so that a build without the capi_cgo tag compiles
// and links no C at all: nothing imports this package unless that tag is set.
// The C half is abi.c next to this file, which is what the cgo import below
// brings in.
package cgoabi

import "unsafe"

/*
#include "abi.h"
*/
import "C"

// Dispatch is the shared host implementation, installed by package capi. It is
// a variable so this package does not import the package that imports it.
var Dispatch func(ctx uint64, op uint32, args, out unsafe.Pointer) int32

// vivaDispatch is the C entry: VivaCall(ctx, op, args, out).
//
//export vivaDispatch
func vivaDispatch(ctx uint64, op uint32, args unsafe.Pointer, out unsafe.Pointer) int32 {
	if Dispatch == nil {
		return 8 // VIVA_ERR_INTERNAL
	}
	return Dispatch(ctx, op, args, out)
}

// CallPointer returns the C-callable entry a plugin receives.
func CallPointer() uintptr { return uintptr(C.callPointer()) }

// CallTwo invokes a C function pointer with two pointer-sized arguments.
func CallTwo(fn uintptr, a, b uint64) int32 {
	return int32(C.callTwo(C.uintptr_t(fn), C.uint64_t(a), C.uint64_t(b)))
}

// CallFour invokes a C function pointer with four pointer-sized arguments.
func CallFour(fn uintptr, a, b, c, d uint64) int32 {
	return int32(C.callFour(C.uintptr_t(fn), C.uint64_t(a), C.uint64_t(b), C.uint64_t(c), C.uint64_t(d)))
}

// CallFive invokes a C function pointer with five pointer-sized arguments.
func CallFive(fn uintptr, a, b, c, d, e uint64) int32 {
	return int32(C.callFive(C.uintptr_t(fn), C.uint64_t(a), C.uint64_t(b), C.uint64_t(c), C.uint64_t(d), C.uint64_t(e)))
}

// CallSix invokes a C function pointer with six pointer-sized arguments.
func CallSix(fn uintptr, a, b, c, d, e, f uint64) int32 {
	return int32(C.callSix(C.uintptr_t(fn), C.uint64_t(a), C.uint64_t(b), C.uint64_t(c), C.uint64_t(d), C.uint64_t(e), C.uint64_t(f)))
}
