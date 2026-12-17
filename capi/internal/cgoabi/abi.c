//go:build capi_cgo && (darwin || linux || windows)

// The cgo side of the host's call entry. It compiles into the package: no
// shared library is built, loaded or shipped.
#include "abi.h"

#include "_cgo_export.h"

typedef int32_t (*viva_two_fn)(uint64_t, uint64_t);
typedef int32_t (*viva_four_fn)(uint64_t, uint64_t, uint64_t, uint64_t);
typedef int32_t (*viva_five_fn)(uint64_t, uint64_t, uint64_t, uint64_t, uint64_t);
typedef int32_t (*viva_six_fn)(uint64_t, uint64_t, uint64_t, uint64_t, uint64_t, uint64_t);

void *callPointer(void) { return (void *)vivaDispatch; }

int32_t callTwo(uintptr_t fn, uint64_t a, uint64_t b) { return ((viva_two_fn)fn)(a, b); }

int32_t callFour(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d) {
    return ((viva_four_fn)fn)(a, b, c, d);
}

int32_t callFive(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d, uint64_t e) {
    return ((viva_five_fn)fn)(a, b, c, d, e);
}

int32_t callSix(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d, uint64_t e, uint64_t f) {
    return ((viva_six_fn)fn)(a, b, c, d, e, f);
}
