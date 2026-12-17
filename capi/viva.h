/*
 * Lithe-viva issue #107: experimental C ABI for in-process Viva UI plugins.
 *
 * This header is the whole contract. A plugin is an ordinary shared library
 * that exports one entry point, `viva_plugin_open`, and declares Viva
 * controls by calling back into the host through the single `VivaCall`
 * function pointer it is handed. The plugin links nothing from Viva and never
 * starts a second Viva, a Go runtime or a window: every control it declares is
 * an ordinary Viva control in the page that mounts it.
 *
 * The host is built with one of two backends (purego by default, cgo with an
 * explicit build tag). A plugin is written against this header alone and does
 * not know or care which one the host uses.
 *
 * This is an experimental, same-build contract: host and plugin must agree on
 * VIVA_ABI_MAJOR, VIVA_ABI_MINOR and VIVA_BUILD_ID. No cross-version
 * compatibility is promised yet.
 *
 * Lifecycle:
 *   - `viva_plugin_open` is called once per activation with the host's call
 *     entry, the host ABI word, a stable `owner` token and a `generation` that
 *     changes on every disable/enable. It returns the plugin's own table and
 *     one instance pointer. A failed open leaves the slot retained and does
 *     not advance the generation; closing a slot retires its owner token
 *     permanently.
 *   - `draw(ctx, instance)` declares UI synchronously on the UI thread. `ctx`
 *     is borrowed for that call only: using it after `draw` returns is an
 *     error (VIVA_ERR_STALE_CTX), as is using it from another thread
 *     (VIVA_ERR_WRONG_THREAD) or after the plugin was disabled
 *     (VIVA_ERR_NOT_ACTIVE).
 *   - `children(ctx, user)` is called synchronously while the container is
 *     declared. When it returns, the host is back in the parent scope, even
 *     when it returned an error.
 *   - `viva_request_redraw` may be called from any thread. It never declares
 *     UI; it bumps the slot's revision so the host declares the slot again.
 *     Requests carrying a stale generation are rejected. A request accepted
 *     while the slot is active is drained before disable calls `stop`; a
 *     request from a disabled slot, or from `stop`, is refused.
 *   - On disable the host drains in-flight calls, then calls `stop(instance)`
 *     and `destroy(instance)`. A stop or destroy error is reported by the
 *     host but does not skip the rest of teardown.
 *
 * Every struct argument is passed by pointer and starts with a `size` field so
 * the host can read only the fields the caller filled in.
 */

#ifndef VIVA_H
#define VIVA_H

#include <stdint.h>
#include <stddef.h>

#if defined(_WIN32)
#  define VIVA_CALL __cdecl
#  if defined(VIVA_BUILDING_HOST)
#    define VIVA_API __declspec(dllexport)
#  else
#    define VIVA_API
#  endif
#else
#  define VIVA_CALL
#  if defined(__GNUC__) || defined(__clang__)
#    define VIVA_API __attribute__((visibility("default")))
#  else
#    define VIVA_API
#  endif
#endif

typedef int32_t VivaStatus;
typedef uint64_t VivaCtx; /* opaque, borrowed only during draw */

#define VIVA_OK ((VivaStatus)0)
#define VIVA_ERR_INVALID_ARG ((VivaStatus)1)
#define VIVA_ERR_STALE_CTX ((VivaStatus)2)
#define VIVA_ERR_WRONG_THREAD ((VivaStatus)3)
#define VIVA_ERR_LIMIT ((VivaStatus)4)
#define VIVA_ERR_CALLBACK ((VivaStatus)5)
#define VIVA_ERR_INCOMPATIBLE ((VivaStatus)6)
#define VIVA_ERR_NOT_ACTIVE ((VivaStatus)7)
#define VIVA_ERR_INTERNAL ((VivaStatus)8)

#define VIVA_ABI_MAJOR 1u
#define VIVA_ABI_MINOR 1u
#define VIVA_BUILD_ID 1u

/* The host ABI word passed to viva_plugin_open:
   major | minor << 16 | build id << 32 | features << 48. */
#define VIVA_HOST_ABI(major, minor, build, features) \
    ((uint64_t)(major) | ((uint64_t)(minor) << 16) | ((uint64_t)(build) << 32) | ((uint64_t)(features) << 48))

#define VIVA_FEATURE_REDRAW (1ull << 0)

/* Operations of the single host call entry. */
#define VIVA_OP_COLUMN 1u
#define VIVA_OP_ROW 2u
#define VIVA_OP_TEXT 3u
#define VIVA_OP_BUTTON 4u
#define VIVA_OP_REDRAW 5u

/* A borrowed UTF-8 span. The host copies it during the call; the plugin keeps
   ownership of the bytes. `len` excludes any terminator. */
typedef struct VivaStr {
    const char *data;
    uint32_t len;
    uint32_t reserved;
} VivaStr;

/* The one host entry: every declaration goes through it.
   `out` is the operation's result, or NULL. */
typedef VivaStatus (VIVA_CALL *VivaCall)(VivaCtx ctx, uint32_t op, const void *args, void *out);

/* A plugin callback the host calls while a container is declared. */
typedef VivaStatus (VIVA_CALL *VivaChildren)(VivaCtx ctx, void *user);

/* VIVA_OP_COLUMN and VIVA_OP_ROW. */
typedef struct VivaBoxArgs {
    uint32_t size; /* sizeof(VivaBoxArgs) */
    uint32_t key;  /* unique among the parent scope's children */
    float grow;
    float gap;
    VivaChildren children; /* may be NULL */
    void *user;
} VivaBoxArgs;

/* VIVA_OP_TEXT. Text is a leaf without identity in Viva, so `key` is reserved
   and ignored by the host; give the key to the row or control around it. */
typedef struct VivaTextArgs {
    uint32_t size; /* sizeof(VivaTextArgs) */
    uint32_t key;
    const VivaStr *text;
} VivaTextArgs;

/* VIVA_OP_BUTTON. `out` is a uint32_t* that the host sets to 1 when the
   button was clicked in this frame and to 0 otherwise. */
typedef struct VivaButtonArgs {
    uint32_t size; /* sizeof(VivaButtonArgs) */
    uint32_t key;
    const VivaStr *label;
} VivaButtonArgs;

/* VIVA_OP_REDRAW. Called with ctx == 0; safe from any thread. */
typedef struct VivaRedrawArgs {
    uint32_t size; /* sizeof(VivaRedrawArgs) */
    uint32_t reserved;
    uint64_t owner;      /* the stable owner token given to viva_plugin_open */
    uint64_t generation; /* the generation given to viva_plugin_open */
} VivaRedrawArgs;

/* What a plugin returns from viva_plugin_open. The host reads it in the
   plugin's memory, so it must stay valid until destroy. */
typedef struct VivaPlugin {
    uint32_t major;
    uint32_t minor;
    uint32_t size;     /* sizeof(VivaPlugin) */
    uint32_t reserved; /* VIVA_BUILD_ID */
    uint64_t features; /* host features this plugin requires */
    VivaStatus (VIVA_CALL *draw)(VivaCtx ctx, void *instance);
    VivaStatus (VIVA_CALL *stop)(void *instance);
    VivaStatus (VIVA_CALL *destroy)(void *instance);
} VivaPlugin;

/* The plugin's single entry point. */
typedef VivaStatus (VIVA_CALL *VivaPluginOpen)(VivaCall call, uint64_t host_abi, uint64_t owner,
                                               uint64_t generation, const VivaPlugin **out_plugin,
                                               void **out_instance);

/* Declaration helpers. They fill the argument structs above and call the host
   entry, so a plugin never writes an opcode by hand. */

static inline VivaStatus viva_column(VivaCall call, VivaCtx ctx, uint32_t key, float grow, float gap,
                                     VivaChildren children, void *user) {
    VivaBoxArgs args = {(uint32_t)sizeof(VivaBoxArgs), key, grow, gap, children, user};
    return call(ctx, VIVA_OP_COLUMN, &args, NULL);
}

static inline VivaStatus viva_row(VivaCall call, VivaCtx ctx, uint32_t key, float grow, float gap,
                                  VivaChildren children, void *user) {
    VivaBoxArgs args = {(uint32_t)sizeof(VivaBoxArgs), key, grow, gap, children, user};
    return call(ctx, VIVA_OP_ROW, &args, NULL);
}

static inline VivaStatus viva_text(VivaCall call, VivaCtx ctx, uint32_t key, const char *text, uint32_t len) {
    VivaStr str = {text, len, 0u};
    VivaTextArgs args = {(uint32_t)sizeof(VivaTextArgs), key, &str};
    return call(ctx, VIVA_OP_TEXT, &args, NULL);
}

static inline VivaStatus viva_button(VivaCall call, VivaCtx ctx, uint32_t key, const char *label, uint32_t len,
                                     uint32_t *clicked) {
    VivaStr str = {label, len, 0u};
    VivaButtonArgs args = {(uint32_t)sizeof(VivaButtonArgs), key, &str};
    return call(ctx, VIVA_OP_BUTTON, &args, clicked);
}

static inline VivaStatus viva_request_redraw(VivaCall call, uint64_t owner, uint64_t generation) {
    VivaRedrawArgs args = {(uint32_t)sizeof(VivaRedrawArgs), 0u, owner, generation};
    return call((VivaCtx)0, VIVA_OP_REDRAW, &args, NULL);
}

/* The ABI is checked at compile time: a plugin built against a different
   layout of these structs does not compile. */
#if defined(__cplusplus)
static_assert(sizeof(VivaStr) == 16, "VivaStr size");
static_assert(offsetof(VivaStr, data) == 0, "VivaStr.data");
static_assert(offsetof(VivaStr, len) == 8, "VivaStr.len");
static_assert(sizeof(VivaBoxArgs) == 32, "VivaBoxArgs size");
static_assert(offsetof(VivaBoxArgs, size) == 0, "VivaBoxArgs.size");
static_assert(offsetof(VivaBoxArgs, key) == 4, "VivaBoxArgs.key");
static_assert(offsetof(VivaBoxArgs, grow) == 8, "VivaBoxArgs.grow");
static_assert(offsetof(VivaBoxArgs, gap) == 12, "VivaBoxArgs.gap");
static_assert(offsetof(VivaBoxArgs, children) == 16, "VivaBoxArgs.children");
static_assert(offsetof(VivaBoxArgs, user) == 24, "VivaBoxArgs.user");
static_assert(sizeof(VivaTextArgs) == 16, "VivaTextArgs size");
static_assert(offsetof(VivaTextArgs, text) == 8, "VivaTextArgs.text");
static_assert(sizeof(VivaButtonArgs) == 16, "VivaButtonArgs size");
static_assert(offsetof(VivaButtonArgs, label) == 8, "VivaButtonArgs.label");
static_assert(sizeof(VivaRedrawArgs) == 24, "VivaRedrawArgs size");
static_assert(offsetof(VivaRedrawArgs, owner) == 8, "VivaRedrawArgs.owner");
static_assert(offsetof(VivaRedrawArgs, generation) == 16, "VivaRedrawArgs.generation");
static_assert(sizeof(VivaPlugin) == 48, "VivaPlugin size");
static_assert(offsetof(VivaPlugin, size) == 8, "VivaPlugin.size");
static_assert(offsetof(VivaPlugin, reserved) == 12, "VivaPlugin.reserved");
static_assert(offsetof(VivaPlugin, features) == 16, "VivaPlugin.features");
static_assert(offsetof(VivaPlugin, draw) == 24, "VivaPlugin.draw");
static_assert(offsetof(VivaPlugin, stop) == 32, "VivaPlugin.stop");
static_assert(offsetof(VivaPlugin, destroy) == 40, "VivaPlugin.destroy");
#elif defined(__STDC_VERSION__) && __STDC_VERSION__ >= 201112L
_Static_assert(sizeof(VivaStr) == 16, "VivaStr size");
_Static_assert(offsetof(VivaStr, data) == 0, "VivaStr.data");
_Static_assert(offsetof(VivaStr, len) == 8, "VivaStr.len");
_Static_assert(sizeof(VivaBoxArgs) == 32, "VivaBoxArgs size");
_Static_assert(offsetof(VivaBoxArgs, size) == 0, "VivaBoxArgs.size");
_Static_assert(offsetof(VivaBoxArgs, key) == 4, "VivaBoxArgs.key");
_Static_assert(offsetof(VivaBoxArgs, grow) == 8, "VivaBoxArgs.grow");
_Static_assert(offsetof(VivaBoxArgs, gap) == 12, "VivaBoxArgs.gap");
_Static_assert(offsetof(VivaBoxArgs, children) == 16, "VivaBoxArgs.children");
_Static_assert(offsetof(VivaBoxArgs, user) == 24, "VivaBoxArgs.user");
_Static_assert(sizeof(VivaTextArgs) == 16, "VivaTextArgs size");
_Static_assert(offsetof(VivaTextArgs, text) == 8, "VivaTextArgs.text");
_Static_assert(sizeof(VivaButtonArgs) == 16, "VivaButtonArgs size");
_Static_assert(offsetof(VivaButtonArgs, label) == 8, "VivaButtonArgs.label");
_Static_assert(sizeof(VivaRedrawArgs) == 24, "VivaRedrawArgs size");
_Static_assert(offsetof(VivaRedrawArgs, owner) == 8, "VivaRedrawArgs.owner");
_Static_assert(offsetof(VivaRedrawArgs, generation) == 16, "VivaRedrawArgs.generation");
_Static_assert(sizeof(VivaPlugin) == 48, "VivaPlugin size");
_Static_assert(offsetof(VivaPlugin, size) == 8, "VivaPlugin.size");
_Static_assert(offsetof(VivaPlugin, reserved) == 12, "VivaPlugin.reserved");
_Static_assert(offsetof(VivaPlugin, features) == 16, "VivaPlugin.features");
_Static_assert(offsetof(VivaPlugin, draw) == 24, "VivaPlugin.draw");
_Static_assert(offsetof(VivaPlugin, stop) == 32, "VivaPlugin.stop");
_Static_assert(offsetof(VivaPlugin, destroy) == 40, "VivaPlugin.destroy");
#endif

#endif /* VIVA_H */
