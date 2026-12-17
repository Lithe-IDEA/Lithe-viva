/*
 * A minimal real client of viva.h: a task list whose state lives in C.
 *
 * It is the acceptance client for both host backends. It includes viva.h and
 * nothing from Viva, links no Viva code, and starts no window, no Go runtime
 * and no second Viva: everything it shows is declared through the single call
 * entry the host hands it.
 *
 * The exported viva_client_* functions are the host test's controls, not part
 * of the ABI contract: they let a test set the scene and read what the client
 * observed.
 */

#include "viva.h"

#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define CLIENT_MAX_TASKS 16
#define CLIENT_BADGE 64

/* The host entry is the same for every instance in a process; keep it so a
   test can request a redraw for an owner/generation after its instance is
   gone. */
static VivaCall client_call;
static VivaStatus client_open_status = VIVA_OK;
static VivaStatus client_stop_redraw_status = VIVA_OK;

/* Defaults of the mutable plugin table; tests can override the header to
   prove an incompatible build is refused by the host. */
static uint32_t client_plugin_major = VIVA_ABI_MAJOR;
static uint32_t client_plugin_minor = VIVA_ABI_MINOR;
static uint32_t client_plugin_build = VIVA_BUILD_ID;
static uint32_t client_plugin_size = (uint32_t)sizeof(VivaPlugin);
static uint64_t client_plugin_features = 0u;

/* The length of a string literal, without its terminator: a plugin declares a
   span, and a span that includes the terminator is a different string. */
#define CLIENT_SPAN(literal) (literal), (uint32_t)(sizeof(literal) - 1)

typedef struct Client {
    VivaCall call;
    uint64_t owner;
    uint64_t generation;

    uint32_t tasks;
    uint32_t fail_row; /* 1-based row whose children callback fails; 0 = none */
    VivaStatus stop_status;
    VivaStatus destroy_status;
    int done[CLIENT_MAX_TASKS];
    int clicks;

    int draw_count;
    uint32_t clicked_last_frame;
    VivaStatus stale_status;  /* status of replaying the previous draw's context */
    VivaStatus redraw_status; /* status of the last redraw request */

    int probe_truncated;
    VivaStatus truncated_status[4]; /* box, text, button, redraw */

    VivaCtx last_ctx; /* kept only to prove the host refuses it afterwards */

    char badge[CLIENT_BADGE];
    uint32_t badge_len;
} Client;

/* One row's children: the row itself is declared by the host, this declares
   what is inside it. `user` points at the caller's stack frame, which is alive
   because the host calls this synchronously. */
typedef struct RowArgs {
    Client *client;
    uint32_t row; /* 0-based */
} RowArgs;

static VivaStatus VIVA_CALL row_children(VivaCtx ctx, void *user);
static VivaStatus VIVA_CALL body_children(VivaCtx ctx, void *user);
static VivaStatus VIVA_CALL badge_children(VivaCtx ctx, void *user);

static VivaStatus VIVA_CALL row_children(VivaCtx ctx, void *user) {
    RowArgs *args = (RowArgs *)user;
    Client *c = args->client;
    char label[64];
    uint32_t clicked = 0;
    int n;
    VivaStatus st;

    if (c->fail_row == args->row + 1) {
        /* Declare one control and then fail. The host must still close the row
           it is inside, so the parent scope comes back for the next sibling. */
        viva_text(c->call, ctx, 1, CLIENT_SPAN("C: failing row"));
        return VIVA_ERR_CALLBACK;
    }

    n = snprintf(label, sizeof label, "%s %u", c->done[args->row] ? "Undo" : "Mark done", args->row + 1);
    if (n < 0) {
        return VIVA_ERR_INTERNAL;
    }
    st = viva_button(c->call, ctx, 1, label, (uint32_t)n, &clicked);
    if (st != VIVA_OK) {
        return st;
    }
    if (clicked) {
        c->done[args->row] = !c->done[args->row];
        c->clicks++;
        c->clicked_last_frame = 1;
        /* The client changed what it shows. A memoised slot is declared again
           only when its revision moves, so ask the host to move it. */
        c->redraw_status = viva_request_redraw(c->call, c->owner, c->generation);
    }
    return VIVA_OK;
}

/* A nested column: depth two under the root column. */
static VivaStatus VIVA_CALL badge_children(VivaCtx ctx, void *user) {
    Client *c = (Client *)user;
    char text[CLIENT_BADGE + 8];
    int n;
    VivaStatus st;

    n = snprintf(text, sizeof text, "Badge: %.*s", (int)c->badge_len, c->badge);
    if (n < 0) {
        return VIVA_ERR_INTERNAL;
    }
    st = viva_text(c->call, ctx, 1, text, (uint32_t)n);
    if (st != VIVA_OK) {
        return st;
    }
    return VIVA_OK;
}

static VivaStatus VIVA_CALL body_children(VivaCtx ctx, void *user) {
    Client *c = (Client *)user;
    char summary[96];
    uint32_t done = 0;
    int n;
    VivaStatus st;

    st = viva_text(c->call, ctx, 1, CLIENT_SPAN("C: tasks"));
    if (st != VIVA_OK) {
        return st;
    }

    for (uint32_t i = 0; i < c->tasks; i++) {
        RowArgs args;
        args.client = c;
        args.row = i;
        st = viva_row(c->call, ctx, 10u + i, 0.0f, 6.0f, row_children, &args);
        if (st != VIVA_OK) {
            return st;
        }
    }

    for (uint32_t i = 0; i < c->tasks && i < CLIENT_MAX_TASKS; i++) {
        if (c->done[i]) {
            done++;
        }
    }
    n = snprintf(summary, sizeof summary, "Completed: %u / Clicks: %d", done, c->clicks);
    if (n < 0) {
        return VIVA_ERR_INTERNAL;
    }
    st = viva_text(c->call, ctx, 2, summary, (uint32_t)n);
    if (st != VIVA_OK) {
        return st;
    }

    st = viva_column(c->call, ctx, 3, 0.0f, 4.0f, badge_children, c);
    if (st != VIVA_OK) {
        return st;
    }
    return VIVA_OK;
}

static VivaStatus VIVA_CALL client_draw(VivaCtx ctx, void *instance) {
    Client *c = (Client *)instance;
    VivaStatus st;

    if (c == NULL || c->call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->draw_count++;
    c->clicked_last_frame = 0;

    st = viva_column(c->call, ctx, 1, 1.0f, 8.0f, body_children, c);
    if (st != VIVA_OK) {
        return st;
    }

    if (c->probe_truncated) {
        uint32_t short_box[4] = {(uint32_t)sizeof short_box, 1u, 0u, 0u};
        uint32_t short_text[2] = {(uint32_t)sizeof short_text, 1u};
        uint32_t short_button[2] = {(uint32_t)sizeof short_button, 1u};
        uint32_t short_redraw[4] = {(uint32_t)sizeof short_redraw, 0u, 0u, 0u};
        uint32_t clicked = 0;
        c->truncated_status[0] = c->call(ctx, VIVA_OP_COLUMN, short_box, NULL);
        c->truncated_status[1] = c->call(ctx, VIVA_OP_TEXT, short_text, NULL);
        c->truncated_status[2] = c->call(ctx, VIVA_OP_BUTTON, short_button, &clicked);
        c->truncated_status[3] = c->call((VivaCtx)0, VIVA_OP_REDRAW, short_redraw, NULL);
    }

    /* The context is borrowed for this call only. Replaying the previous
       draw's context must be refused, and the host must keep declaring after
       the refusal. */
    if (c->last_ctx != 0) {
        c->stale_status = viva_text(c->call, c->last_ctx, 900, CLIENT_SPAN("C: stale"));
    }
    c->last_ctx = ctx;
    return VIVA_OK;
}

static VivaStatus VIVA_CALL client_stop(void *instance) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    /* The context of the last draw is dead by now, and so is the entry. A
       stop callback that asks for a redraw is a reentrant host call while the
       slot is draining; it must be refused without deadlocking. */
    c->last_ctx = 0;
    client_stop_redraw_status = viva_request_redraw(c->call, c->owner, c->generation);
    return c->stop_status;
}

static VivaStatus VIVA_CALL client_destroy(void *instance) {
    Client *c = (Client *)instance;
    VivaStatus status;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    status = c->destroy_status;
    free(instance);
    return status;
}

static VivaPlugin client_plugin;

static void reset_plugin_header(void) {
    client_plugin_major = VIVA_ABI_MAJOR;
    client_plugin_minor = VIVA_ABI_MINOR;
    client_plugin_build = VIVA_BUILD_ID;
    client_plugin_size = (uint32_t)sizeof(VivaPlugin);
    client_plugin_features = 0u;
}

VIVA_API VivaStatus VIVA_CALL viva_plugin_open(VivaCall call, uint64_t host_abi, uint64_t owner,
                                               uint64_t generation, const VivaPlugin **out_plugin,
                                               void **out_instance) {
    uint32_t major = (uint32_t)(host_abi & 0xffffu);
    uint32_t minor = (uint32_t)((host_abi >> 16) & 0xffffu);
    uint32_t build = (uint32_t)((host_abi >> 32) & 0xffffu);
    Client *c;

    if (call == NULL || out_plugin == NULL || out_instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    if (client_open_status != VIVA_OK) {
        return client_open_status;
    }
    if (major != VIVA_ABI_MAJOR || minor != VIVA_ABI_MINOR || build != VIVA_BUILD_ID) {
        return VIVA_ERR_INCOMPATIBLE;
    }
    c = (Client *)calloc(1, sizeof *c);
    if (c == NULL) {
        return VIVA_ERR_INTERNAL;
    }
    client_call = call;
    c->call = call;
    c->owner = owner;
    c->generation = generation;
    c->tasks = 3;
    c->badge_len = 2;
    memcpy(c->badge, "on", 2);
    client_plugin = (VivaPlugin){
        client_plugin_major,
        client_plugin_minor,
        client_plugin_size,
        client_plugin_build,
        client_plugin_features,
        client_draw,
        client_stop,
        client_destroy,
    };
    *out_plugin = &client_plugin;
    *out_instance = c;
    return VIVA_OK;
}

/* ---- host test controls ------------------------------------------------- */

VIVA_API VivaStatus VIVA_CALL viva_client_configure(void *instance, uint32_t tasks, uint32_t fail_row) {
    Client *c = (Client *)instance;
    if (c == NULL || tasks > CLIENT_MAX_TASKS) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->tasks = tasks;
    c->fail_row = fail_row;
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_badge(void *instance, const char *text, uint32_t len) {
    Client *c = (Client *)instance;
    if (c == NULL || text == NULL || len > CLIENT_BADGE) {
        return VIVA_ERR_INVALID_ARG;
    }
    memcpy(c->badge, text, len);
    c->badge_len = len;
    c->redraw_status = viva_request_redraw(c->call, c->owner, c->generation);
    return c->redraw_status;
}

VIVA_API int32_t VIVA_CALL viva_client_draw_count(void *instance) {
    Client *c = (Client *)instance;
    return c == NULL ? -1 : (int32_t)c->draw_count;
}

VIVA_API int32_t VIVA_CALL viva_client_stale_status(void *instance) {
    Client *c = (Client *)instance;
    return c == NULL ? -1 : (int32_t)c->stale_status;
}

VIVA_API int32_t VIVA_CALL viva_client_redraw_status(void *instance) {
    Client *c = (Client *)instance;
    return c == NULL ? -1 : (int32_t)c->redraw_status;
}

VIVA_API int32_t VIVA_CALL viva_client_clicked(void *instance) {
    Client *c = (Client *)instance;
    return c == NULL ? -1 : (int32_t)c->clicked_last_frame;
}

VIVA_API int32_t VIVA_CALL viva_client_generation(void *instance) {
    Client *c = (Client *)instance;
    return c == NULL ? -1 : (int32_t)c->generation;
}

/* Requests a redraw for an explicit owner and generation, without going
   through an instance that may already have been destroyed. */
VIVA_API VivaStatus VIVA_CALL viva_client_request_redraw(void *instance, uint64_t owner, uint64_t generation) {
    (void)instance;
    if (client_call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    return viva_request_redraw(client_call, owner, generation);
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_open_status(void *instance, int32_t status) {
    (void)instance;
    client_open_status = (VivaStatus)status;
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_callback_status(void *instance, int32_t stop_status, int32_t destroy_status) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->stop_status = (VivaStatus)stop_status;
    c->destroy_status = (VivaStatus)destroy_status;
    return VIVA_OK;
}

VIVA_API int32_t VIVA_CALL viva_client_stop_redraw_status(void *instance) {
    (void)instance;
    return (int32_t)client_stop_redraw_status;
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_plugin_header(void *instance, uint64_t abi, uint64_t build_and_size) {
    (void)instance;
    client_plugin_major = (uint32_t)(abi & 0xffffffffu);
    client_plugin_minor = (uint32_t)(abi >> 32);
    client_plugin_build = (uint32_t)(build_and_size & 0xffffffffu);
    client_plugin_size = (uint32_t)(build_and_size >> 32);
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_plugin_features(void *instance, uint64_t features) {
    (void)instance;
    client_plugin_features = features;
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_client_reset_plugin_header(void *instance) {
    (void)instance;
    reset_plugin_header();
    return VIVA_OK;
}

VIVA_API VivaStatus VIVA_CALL viva_client_set_truncated_probe(void *instance, int32_t enabled) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->probe_truncated = enabled != 0;
    return VIVA_OK;
}

VIVA_API int32_t VIVA_CALL viva_client_truncated_status(void *instance, uint32_t which) {
    Client *c = (Client *)instance;
    if (c == NULL || which >= 4u) {
        return -1;
    }
    return (int32_t)c->truncated_status[which];
}
