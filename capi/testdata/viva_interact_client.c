/*
 * The interaction acceptance client of viva.h: stable string keys, focus
 * requests and focus-change callbacks, keyboard callbacks with a handled
 * return, hover/press/focus state, accessibility role/label and cancellable
 * deferred callbacks.
 *
 * Like viva_client.c it includes viva.h and nothing from Viva, links no Viva
 * code and goes through the single VivaCall entry. The exported
 * viva_interact_* functions are host test controls, not part of the ABI.
 */

#include "viva.h"

#include <stdint.h>
#include <stdlib.h>
#include <string.h>

#define INTERACT_TOKEN_SLOTS 8

#define SPAN(literal) { (literal), (uint32_t)(sizeof(literal) - 1), 0u }

typedef struct Client {
    VivaCall call;
    uint64_t owner;
    uint64_t generation;

    uint32_t scene;
    uint32_t key_mode;   /* 0 = unhandled, 1 = handled */
    uint32_t probe;      /* bit 0 = stale focus/control probe */
    uint32_t draw_after; /* 0 = off, else token slot + 1 */

    VivaStatus stale_focus_status;
    VivaStatus stale_control_status;
    VivaStatus last_status;
    uint64_t tokens[INTERACT_TOKEN_SLOTS];
    uint32_t state[2];
} Client;

static VivaCall saved_call;
static uint64_t saved_owner;
static uint64_t saved_generation;

static int focus_gained;
static int focus_lost;
static int focus_last_key;
static int focus_owner_ok = 1;
static int focus_generation_ok = 1;
static int focus_bad;

static int key_events;
static int key_last_code;
static int key_last_modifiers;
static int key_text_len;
static int key_first_text;
static int key_owner_ok = 1;
static int key_generation_ok = 1;

static int deferred_runs;
static int deferred_owner_ok = 1;
static int deferred_generation_ok = 1;
static int deferred_token_ok = 1;

static void reset_stats(void) {
    focus_gained = 0;
    focus_lost = 0;
    focus_last_key = 0;
    focus_owner_ok = 1;
    focus_generation_ok = 1;
    focus_bad = 0;
    key_events = 0;
    key_last_code = 0;
    key_last_modifiers = 0;
    key_text_len = 0;
    key_first_text = 0;
    key_owner_ok = 1;
    key_generation_ok = 1;
    deferred_runs = 0;
    deferred_owner_ok = 1;
    deferred_generation_ok = 1;
    deferred_token_ok = 1;
}

static void VIVA_CALL on_focus(uint64_t owner, uint64_t generation, const VivaFocusEvent *event, void *user) {
    (void)user;
    if (event == NULL || event->size != sizeof(VivaFocusEvent)) {
        focus_bad = 1;
        return;
    }
    if (owner != saved_owner) {
        focus_owner_ok = 0;
    }
    if (generation != saved_generation) {
        focus_generation_ok = 0;
    }
    focus_last_key = (int)event->key;
    if (event->focused != 0) {
        focus_gained++;
    } else {
        focus_lost++;
    }
}

static int32_t VIVA_CALL on_key(uint64_t owner, uint64_t generation, const VivaKeyEvent *event, void *user) {
    Client *c = (Client *)user;
    if (c == NULL || event == NULL || event->size != sizeof(VivaKeyEvent)) {
        return 0;
    }
    key_events++;
    key_last_code = (int)event->key;
    key_last_modifiers = (int)event->modifiers;
    key_text_len = (int)event->text.len;
    if (event->text.len > 0 && event->text.data != NULL) {
        key_first_text = (unsigned char)event->text.data[0];
    }
    if (owner != c->owner) {
        key_owner_ok = 0;
    }
    if (generation != c->generation) {
        key_generation_ok = 0;
    }
    return c->key_mode != 0 ? 1 : 0;
}

static void VIVA_CALL on_deferred(uint64_t owner, uint64_t generation, uint64_t token, void *user) {
    (void)user;
    deferred_runs++;
    if (owner != saved_owner) {
        deferred_owner_ok = 0;
    }
    if (generation != saved_generation) {
        deferred_generation_ok = 0;
    }
    if (token == 0) {
        deferred_token_ok = 0;
    }
}

static VivaLayoutArgs control_layout(void) {
    VivaLayoutArgs l;
    memset(&l, 0, sizeof l);
    l.size = (uint32_t)sizeof(VivaLayoutArgs);
    l.mask = VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT;
    l.width = 240.0f;
    l.height = 36.0f;
    return l;
}

static VivaStatus declare_control(Client *c, VivaCtx ctx, uint32_t key, uint32_t role, const VivaStr *label,
                                  uint32_t state_slot) {
    VivaLayoutArgs l = control_layout();
    VivaFocusArgs f = { (uint32_t)sizeof(VivaFocusArgs), 0u, 0u, 0u, on_focus, NULL, c->owner, c->generation };
    VivaControlArgs a = { (uint32_t)sizeof(VivaControlArgs), key, role, 0u, label, on_key, c, c->owner,
                          c->generation };
    VivaStatus st;

    st = viva_layout(c->call, ctx, &l);
    if (st != VIVA_OK) {
        return st;
    }
    st = viva_focus(c->call, ctx, &f);
    if (st != VIVA_OK) {
        return st;
    }
    st = viva_key(c->call, ctx, label->data, label->len);
    if (st != VIVA_OK) {
        return st;
    }
    return viva_control(c->call, ctx, &a, &c->state[state_slot]);
}

static VivaStatus VIVA_CALL client_draw(VivaCtx ctx, void *instance) {
    Client *c = (Client *)instance;
    VivaStr label_a = SPAN("Interact A");
    VivaStr label_b = SPAN("Interact B");
    VivaStatus st;

    if (c == NULL || c->call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    if ((c->probe & 1u) != 0u) {
        VivaFocusArgs sf = { (uint32_t)sizeof(VivaFocusArgs), 0u, 0u, 0u, on_focus, c, c->owner,
                             c->generation - 1u };
        VivaControlArgs sc = { (uint32_t)sizeof(VivaControlArgs), 99u, VIVA_ROLE_BUTTON, 0u, NULL, on_key, c,
                               c->owner, c->generation - 1u };
        uint32_t unused = 0u;
        c->stale_focus_status = viva_focus(c->call, ctx, &sf);
        c->stale_control_status = viva_control(c->call, ctx, &sc, &unused);
    }
    if (c->scene == 0u) {
        st = declare_control(c, ctx, 11u, VIVA_ROLE_BUTTON, &label_a, 0u);
        if (st != VIVA_OK) {
            return st;
        }
        st = declare_control(c, ctx, 12u, VIVA_ROLE_SLIDER, &label_b, 1u);
        if (st != VIVA_OK) {
            return st;
        }
    }
    if (c->draw_after != 0u) {
        uint32_t slot = c->draw_after - 1u;
        c->draw_after = 0u;
        if (slot < INTERACT_TOKEN_SLOTS) {
            c->last_status = viva_after(c->call, c->owner, c->generation, on_deferred, NULL, &c->tokens[slot]);
        } else {
            c->last_status = VIVA_ERR_INVALID_ARG;
        }
    }
    return VIVA_OK;
}

static VivaStatus VIVA_CALL client_stop(void *instance) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    return VIVA_OK;
}

static VivaStatus VIVA_CALL client_destroy(void *instance) {
    if (instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    free(instance);
    return VIVA_OK;
}

static VivaPlugin client_plugin;

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_plugin_open(VivaCall call, uint64_t host_abi, uint64_t owner,
                                               uint64_t generation, const VivaPlugin **out_plugin,
                                               void **out_instance) {
    uint32_t major = (uint32_t)(host_abi & 0xffffu);
    uint32_t minor = (uint32_t)((host_abi >> 16) & 0xffffu);
    uint32_t build = (uint32_t)((host_abi >> 32) & 0xffffu);
    Client *c;

    if (call == NULL || out_plugin == NULL || out_instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    if (major != VIVA_ABI_MAJOR || minor != VIVA_ABI_MINOR || build != VIVA_BUILD_ID) {
        return VIVA_ERR_INCOMPATIBLE;
    }
    c = (Client *)calloc(1, sizeof *c);
    if (c == NULL) {
        return VIVA_ERR_INTERNAL;
    }
    c->call = call;
    c->owner = owner;
    c->generation = generation;
    saved_call = call;
    saved_owner = owner;
    saved_generation = generation;
    reset_stats();
    client_plugin = (VivaPlugin){
        VIVA_ABI_MAJOR,
        VIVA_ABI_MINOR,
        (uint32_t)sizeof(VivaPlugin),
        VIVA_BUILD_ID,
        0u,
        client_draw,
        client_stop,
        client_destroy,
    };
    *out_plugin = &client_plugin;
    *out_instance = c;
    return VIVA_OK;
}

/* ---- host test controls ------------------------------------------------- */

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_set_scene(void *instance, uint32_t scene) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->scene = scene;
    return VIVA_OK;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_set_key_mode(void *instance, uint32_t mode) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->key_mode = mode;
    return VIVA_OK;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_set_probe(void *instance, uint32_t probe) {
    Client *c = (Client *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->probe = probe;
    return VIVA_OK;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_set_draw_after(void *instance, uint32_t slot) {
    Client *c = (Client *)instance;
    if (c == NULL || slot >= INTERACT_TOKEN_SLOTS) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->draw_after = slot + 1u;
    return VIVA_OK;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_reset_stats(void *instance) {
    (void)instance;
    reset_stats();
    return VIVA_OK;
}

VIVA_PLUGIN_EXPORT int32_t VIVA_CALL viva_interact_stat(void *instance, uint32_t which) {
    Client *c = (Client *)instance;
    switch (which) {
    case 0: return focus_gained;
    case 1: return focus_lost;
    case 2: return focus_last_key;
    case 3: return focus_owner_ok;
    case 4: return focus_generation_ok;
    case 5: return key_events;
    case 6: return key_last_code;
    case 7: return key_last_modifiers;
    case 8: return key_text_len;
    case 9: return key_first_text;
    case 10: return key_owner_ok;
    case 11: return key_generation_ok;
    case 12: return deferred_runs;
    case 13: return deferred_owner_ok;
    case 14: return deferred_generation_ok;
    case 15: return deferred_token_ok;
    case 16: return c != NULL ? (int32_t)c->stale_focus_status : -1;
    case 17: return c != NULL ? (int32_t)c->stale_control_status : -1;
    case 18: return c != NULL ? (int32_t)c->last_status : -1;
    case 19: return focus_bad;
    default: return -1;
    }
}

VIVA_PLUGIN_EXPORT int32_t VIVA_CALL viva_interact_state(void *instance, uint32_t which) {
    Client *c = (Client *)instance;
    if (c == NULL || which >= 2u) {
        return -1;
    }
    return (int32_t)c->state[which];
}

VIVA_PLUGIN_EXPORT int32_t VIVA_CALL viva_interact_has_token(void *instance, uint32_t slot) {
    Client *c = (Client *)instance;
    if (c == NULL || slot >= INTERACT_TOKEN_SLOTS) {
        return 0;
    }
    return c->tokens[slot] != 0u ? 1 : 0;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_after(void *instance, uint64_t slot, uint64_t generation) {
    Client *c = (Client *)instance;
    uint64_t gen;
    uint64_t token = 0u;
    VivaStatus st;

    if (c == NULL || slot >= INTERACT_TOKEN_SLOTS) {
        return VIVA_ERR_INVALID_ARG;
    }
    gen = generation == 0u ? c->generation : generation;
    st = viva_after(c->call, c->owner, gen, on_deferred, NULL, &token);
    if (st == VIVA_OK) {
        c->tokens[slot] = token;
    }
    return st;
}

VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_cancel(void *instance, uint64_t slot, uint64_t generation) {
    Client *c = (Client *)instance;
    uint64_t gen;

    if (c == NULL || slot >= INTERACT_TOKEN_SLOTS) {
        return VIVA_ERR_INVALID_ARG;
    }
    gen = generation == 0u ? c->generation : generation;
    return viva_cancel_after(c->call, c->owner, gen, c->tokens[slot]);
}

/* Calls viva_after with the last opened slot's call/owner even after it was
   closed: the host must refuse a stale owner without calling anything. */
VIVA_PLUGIN_EXPORT VivaStatus VIVA_CALL viva_interact_after_after_close(void *instance, uint64_t generation, uint64_t unused) {
    uint64_t gen;
    uint64_t token = 0u;
    (void)instance;
    (void)unused;
    if (saved_call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    gen = generation == 0u ? saved_generation : generation;
    return viva_after(saved_call, saved_owner, gen, on_deferred, NULL, &token);
}
