/* A small C plugin for capi/parity_*_test.go: a static scene that exercises
   Column, Row with several children, nested containers, Text and Button. The
   parity test declares the same scene in Go and compares labels, hit
   rectangles, focus and pixels against this client on both host backends. */

#include "viva.h"

#include <stdlib.h>

#define PARITY_SPAN(s) (s), (uint32_t)(sizeof(s) - 1u)

typedef struct ParityInstance {
    VivaCall call;
    VivaPlugin table;
} ParityInstance;

static VivaStatus VIVA_CALL parity_row_one(VivaCtx ctx, void *user);
static VivaStatus VIVA_CALL parity_row_two(VivaCtx ctx, void *user);
static VivaStatus VIVA_CALL parity_inner(VivaCtx ctx, void *user);
static VivaStatus VIVA_CALL parity_root(VivaCtx ctx, void *user);

static VivaStatus VIVA_CALL parity_row_one(VivaCtx ctx, void *user) {
    ParityInstance *p = (ParityInstance *)user;
    uint32_t clicked = 0;
    VivaStatus st;

    st = viva_text(p->call, ctx, 1, PARITY_SPAN("Row one: text"));
    if (st != VIVA_OK) {
        return st;
    }
    st = viva_button(p->call, ctx, 2, PARITY_SPAN("Row one: A"), &clicked);
    if (st != VIVA_OK) {
        return st;
    }
    return viva_button(p->call, ctx, 3, PARITY_SPAN("Row one: B"), &clicked);
}

static VivaStatus VIVA_CALL parity_inner(VivaCtx ctx, void *user) {
    ParityInstance *p = (ParityInstance *)user;
    uint32_t clicked = 0;
    VivaStatus st;

    st = viva_text(p->call, ctx, 1, PARITY_SPAN("Inner: text"));
    if (st != VIVA_OK) {
        return st;
    }
    return viva_button(p->call, ctx, 2, PARITY_SPAN("Inner: button"), &clicked);
}

static VivaStatus VIVA_CALL parity_row_two(VivaCtx ctx, void *user) {
    ParityInstance *p = (ParityInstance *)user;
    VivaStatus st;

    st = viva_column(p->call, ctx, 1, 0.0f, 2.0f, parity_inner, p);
    if (st != VIVA_OK) {
        return st;
    }
    return viva_text(p->call, ctx, 2, PARITY_SPAN("Row two: tail"));
}

static VivaStatus VIVA_CALL parity_root(VivaCtx ctx, void *user) {
    ParityInstance *p = (ParityInstance *)user;
    VivaStatus st;

    st = viva_text(p->call, ctx, 1, PARITY_SPAN("Parity: root"));
    if (st != VIVA_OK) {
        return st;
    }
    st = viva_row(p->call, ctx, 2, 0.0f, 8.0f, parity_row_one, p);
    if (st != VIVA_OK) {
        return st;
    }
    st = viva_row(p->call, ctx, 3, 0.0f, 12.0f, parity_row_two, p);
    if (st != VIVA_OK) {
        return st;
    }
    return viva_text(p->call, ctx, 4, PARITY_SPAN("Parity: end"));
}

static VivaStatus VIVA_CALL parity_draw(VivaCtx ctx, void *instance) {
    ParityInstance *p = (ParityInstance *)instance;
    if (p == NULL || p->call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    return viva_column(p->call, ctx, 1, 1.0f, 6.0f, parity_root, p);
}

static VivaStatus VIVA_CALL parity_stop(void *instance) {
    return instance == NULL ? VIVA_ERR_INVALID_ARG : VIVA_OK;
}

static VivaStatus VIVA_CALL parity_destroy(void *instance) {
    if (instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    free(instance);
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_plugin_open(VivaCall call, uint64_t host_abi, uint64_t owner,
                                               uint64_t generation, const VivaPlugin **out_plugin,
                                               void **out_instance) {
    uint32_t major = (uint32_t)(host_abi & 0xffffu);
    uint32_t minor = (uint32_t)((host_abi >> 16) & 0xffffu);
    uint32_t build = (uint32_t)((host_abi >> 32) & 0xffffu);
    ParityInstance *p;

    (void)owner;
    (void)generation;
    if (call == NULL || out_plugin == NULL || out_instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    if (major != VIVA_ABI_MAJOR || minor != VIVA_ABI_MINOR || build != VIVA_BUILD_ID) {
        return VIVA_ERR_INCOMPATIBLE;
    }
    p = (ParityInstance *)calloc(1, sizeof *p);
    if (p == NULL) {
        return VIVA_ERR_INTERNAL;
    }
    p->call = call;
    p->table = (VivaPlugin){
        VIVA_ABI_MAJOR,
        VIVA_ABI_MINOR,
        (uint32_t)sizeof(VivaPlugin),
        VIVA_BUILD_ID,
        0u,
        parity_draw,
        parity_stop,
        parity_destroy,
    };
    *out_plugin = &p->table;
    *out_instance = p;
    return VIVA_OK;
}
