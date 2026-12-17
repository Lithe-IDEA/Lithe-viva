/* The C half of the cgo trampoline: the host's call entry pointer and the two
   helpers that call a plugin's C function pointers. Compiled into the package,
   not into a shared library. */
#ifndef VIVA_CAPI_CGOABI_H
#define VIVA_CAPI_CGOABI_H

#include <stdint.h>
#include <stddef.h>

void *callPointer(void);
int32_t callTwo(uintptr_t fn, uint64_t a, uint64_t b);
int32_t callFour(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d);
int32_t callFive(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d, uint64_t e);
int32_t callSix(uintptr_t fn, uint64_t a, uint64_t b, uint64_t c, uint64_t d, uint64_t e, uint64_t f);

#endif /* VIVA_CAPI_CGOABI_H */
