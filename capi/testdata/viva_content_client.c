/*
 * The acceptance client for the content operations of viva.h: styled
 * paragraphs, icons and button variants. Like viva_client.c it includes viva.h
 * and nothing from Viva, and declares everything through the single call entry
 * the host hands it.
 *
 * The exported viva_content_* functions are the host test's controls, not part
 * of the ABI contract: they let a test choose the scene, run status probes and
 * read what the client observed.
 */

#include "viva.h"

#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define CONTENT_SPAN(literal) (literal), (uint32_t)(sizeof(literal) - 1)
#define CONTENT_PROBE_MAX 48

static VivaStr content_str(const char *text, uint32_t len) {
    VivaStr s = {text, len, 0u};
    return s;
}

#define CONTENT_STR(literal) content_str((literal), (uint32_t)(sizeof(literal) - 1))

typedef struct Content {
    VivaCall call;
    uint64_t owner;
    uint64_t generation;

    uint32_t scene; /* 0 = empty, 1 = paragraphs, 2 = icons, 3 = button variants */
    uint32_t probe; /* 0 = off, 1 = content status probes */
    VivaStatus probe_status[CONTENT_PROBE_MAX];
    uint32_t clicks;
    uint32_t clicked_last_frame;
} Content;

static VivaLayoutArgs new_layout(uint32_t mask) {
    VivaLayoutArgs l;
    memset(&l, 0, sizeof l);
    l.size = (uint32_t)sizeof l;
    l.mask = mask;
    return l;
}

static VivaStyleArgs new_style(uint32_t mask) {
    VivaStyleArgs s;
    memset(&s, 0, sizeof s);
    s.size = (uint32_t)sizeof s;
    s.mask = mask;
    return s;
}

static VivaParagraphArgs new_paragraph(uint32_t mask) {
    VivaParagraphArgs p;
    memset(&p, 0, sizeof p);
    p.size = (uint32_t)sizeof p;
    p.mask = mask;
    return p;
}

static VivaColor semantic_color(uint32_t token) {
    VivaColor c;
    memset(&c, 0, sizeof c);
    c.token = token;
    return c;
}

/* ---- paragraph scene ---------------------------------------------------- */

static VivaStatus VIVA_CALL paragraph_children(VivaCtx ctx, void *user) {
    Content *c = (Content *)user;
    VivaLayoutArgs l;
    VivaParagraphArgs p;
    VivaStatus st;
    VivaStr str;

    /* A single-line styled Text. */
    l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT);
    l.width = 280.0f;
    l.height = 28.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    p = new_paragraph(VIVA_TEXT_FONT_SIZE | VIVA_TEXT_WEIGHT | VIVA_TEXT_COLOR);
    str = CONTENT_STR("T: single");
    p.text = &str;
    p.font_size = 20.0f;
    p.weight = 0.40f;
    p.color = semantic_color(VIVA_COLOR_PRIMARY);
    if ((st = viva_paragraph(c->call, ctx, &p)) != VIVA_OK) {
        return st;
    }

    /* A wrapped paragraph with no line cap. */
    l = new_layout(VIVA_LAYOUT_WIDTH);
    l.width = 200.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    p = new_paragraph(VIVA_TEXT_MAX_LINES | VIVA_TEXT_FONT_SIZE | VIVA_TEXT_WEIGHT | VIVA_TEXT_COLOR);
    str = CONTENT_STR("T: wrapped paragraph that breaks across lines");
    p.text = &str;
    p.max_lines = 0;
    p.font_size = 14.0f;
    p.weight = 0.15f;
    p.color = semantic_color(VIVA_COLOR_MUTED_FOREGROUND);
    if ((st = viva_paragraph(c->call, ctx, &p)) != VIVA_OK) {
        return st;
    }

    /* A truncated paragraph capped at two lines. */
    l = new_layout(VIVA_LAYOUT_WIDTH);
    l.width = 180.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    p = new_paragraph(VIVA_TEXT_MAX_LINES | VIVA_TEXT_FONT_SIZE | VIVA_TEXT_WEIGHT | VIVA_TEXT_COLOR);
    str = CONTENT_STR("T: truncated paragraph with more words than fit in two lines of text");
    p.text = &str;
    p.max_lines = 2;
    p.font_size = 14.0f;
    p.weight = 0.23f;
    p.color = semantic_color(VIVA_COLOR_DANGER);
    if ((st = viva_paragraph(c->call, ctx, &p)) != VIVA_OK) {
        return st;
    }

    /* A one-line paragraph ending with an ellipsis. */
    l = new_layout(VIVA_LAYOUT_WIDTH);
    l.width = 140.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    p = new_paragraph(VIVA_TEXT_MAX_LINES | VIVA_TEXT_FONT_SIZE);
    str = CONTENT_STR("T: ellipsized single line that keeps going past the edge");
    p.text = &str;
    p.max_lines = 1;
    p.font_size = 16.0f;
    if ((st = viva_paragraph(c->call, ctx, &p)) != VIVA_OK) {
        return st;
    }

    /* An unstyled paragraph is one clipped line with the theme defaults. */
    p = new_paragraph(0u);
    str = CONTENT_STR("T: plain");
    p.text = &str;
    return viva_paragraph(c->call, ctx, &p);
}

static VivaStatus draw_paragraph_scene(Content *c, VivaCtx ctx) {
    VivaLayoutArgs l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT | VIVA_LAYOUT_GAP |
                                  VIVA_LAYOUT_PAD_TOP | VIVA_LAYOUT_PAD_RIGHT |
                                  VIVA_LAYOUT_PAD_BOTTOM | VIVA_LAYOUT_PAD_LEFT);
    VivaStatus st;
    l.width = 340.0f;
    l.height = 280.0f;
    l.gap = 8.0f;
    l.pad_top = 10.0f;
    l.pad_right = 10.0f;
    l.pad_bottom = 10.0f;
    l.pad_left = 10.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    return viva_column(c->call, ctx, 1, 0.0f, 8.0f, paragraph_children, c);
}

/* ---- icon scene --------------------------------------------------------- */

static VivaStatus VIVA_CALL icon_children(VivaCtx ctx, void *user) {
    Content *c = (Content *)user;
    VivaLayoutArgs l;
    VivaStyleArgs s;
    VivaIconArgs icon;
    VivaPathCommand check_cmds[3];
    VivaPathCommand fill_cmds[5];
    VivaPathCommand curve_cmds[5];
    VivaStatus st;

    /* A stroked check mark. */
    check_cmds[0] = (VivaPathCommand){VIVA_PATH_MOVE, 4.0f, 12.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    check_cmds[1] = (VivaPathCommand){VIVA_PATH_LINE, 9.0f, 17.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    check_cmds[2] = (VivaPathCommand){VIVA_PATH_LINE, 20.0f, 6.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT);
    l.width = 24.0f;
    l.height = 24.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    s = new_style(VIVA_STYLE_FOREGROUND);
    s.foreground = semantic_color(VIVA_COLOR_PRIMARY);
    if ((st = viva_style(c->call, ctx, &s)) != VIVA_OK) {
        return st;
    }
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.stroke = 2.0f;
    icon.cap = VIVA_CAP_ROUND;
    icon.join = VIVA_JOIN_ROUND;
    icon.command_count = 3u;
    icon.commands = check_cmds;
    if ((st = viva_icon(c->call, ctx, &icon)) != VIVA_OK) {
        return st;
    }

    /* A filled square. */
    fill_cmds[0] = (VivaPathCommand){VIVA_PATH_MOVE, 4.0f, 4.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    fill_cmds[1] = (VivaPathCommand){VIVA_PATH_LINE, 20.0f, 4.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    fill_cmds[2] = (VivaPathCommand){VIVA_PATH_LINE, 20.0f, 20.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    fill_cmds[3] = (VivaPathCommand){VIVA_PATH_LINE, 4.0f, 20.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    fill_cmds[4] = (VivaPathCommand){VIVA_PATH_CLOSE, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT);
    l.width = 32.0f;
    l.height = 32.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    s = new_style(VIVA_STYLE_FOREGROUND);
    s.foreground = semantic_color(VIVA_COLOR_DANGER);
    if ((st = viva_style(c->call, ctx, &s)) != VIVA_OK) {
        return st;
    }
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.stroke = 0.0f;
    icon.cap = VIVA_CAP_BUTT;
    icon.join = VIVA_JOIN_MITER;
    icon.command_count = 5u;
    icon.commands = fill_cmds;
    if ((st = viva_icon(c->call, ctx, &icon)) != VIVA_OK) {
        return st;
    }

    /* A curved outline covering quad and cubic commands. */
    curve_cmds[0] = (VivaPathCommand){VIVA_PATH_MOVE, 12.0f, 3.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    curve_cmds[1] = (VivaPathCommand){VIVA_PATH_QUAD, 12.0f, 15.0f, 18.0f, 9.0f, 0.0f, 0.0f};
    curve_cmds[2] = (VivaPathCommand){VIVA_PATH_CUBIC, 6.0f, 12.0f, 9.0f, 18.0f, 6.0f, 15.0f};
    curve_cmds[3] = (VivaPathCommand){VIVA_PATH_LINE, 12.0f, 3.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    curve_cmds[4] = (VivaPathCommand){VIVA_PATH_CLOSE, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT);
    l.width = 20.0f;
    l.height = 20.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    s = new_style(VIVA_STYLE_FOREGROUND);
    s.foreground = semantic_color(VIVA_COLOR_SUCCESS);
    if ((st = viva_style(c->call, ctx, &s)) != VIVA_OK) {
        return st;
    }
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.view_height = 24.0f;
    icon.stroke = 1.5f;
    icon.cap = VIVA_CAP_SQUARE;
    icon.join = VIVA_JOIN_BEVEL;
    icon.command_count = 5u;
    icon.commands = curve_cmds;
    return viva_icon(c->call, ctx, &icon);
}

static VivaStatus draw_icon_scene(Content *c, VivaCtx ctx) {
    VivaLayoutArgs l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT | VIVA_LAYOUT_GAP |
                                  VIVA_LAYOUT_PAD_TOP | VIVA_LAYOUT_PAD_RIGHT |
                                  VIVA_LAYOUT_PAD_BOTTOM | VIVA_LAYOUT_PAD_LEFT);
    VivaStatus st;
    l.width = 220.0f;
    l.height = 220.0f;
    l.gap = 8.0f;
    l.pad_top = 8.0f;
    l.pad_right = 8.0f;
    l.pad_bottom = 8.0f;
    l.pad_left = 8.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    return viva_column(c->call, ctx, 1, 0.0f, 8.0f, icon_children, c);
}

/* ---- button variant scene ----------------------------------------------- */

typedef struct VariantRow {
    uint32_t variant;
    uint32_t key;
    const char *label;
    uint32_t label_len;
} VariantRow;

static VivaStatus VIVA_CALL button_variant_children(VivaCtx ctx, void *user) {
    static const VariantRow rows[] = {
        {VIVA_BUTTON_DEFAULT, 1u, "B: default", 10u},
        {VIVA_BUTTON_PRIMARY, 2u, "B: primary", 10u},
        {VIVA_BUTTON_SECONDARY, 3u, "B: secondary", 12u},
        {VIVA_BUTTON_DANGER, 4u, "B: danger", 9u},
        {VIVA_BUTTON_WARNING, 5u, "B: warning", 10u},
        {VIVA_BUTTON_SUCCESS, 6u, "B: success", 10u},
        {VIVA_BUTTON_INFO, 7u, "B: info", 7u},
        {VIVA_BUTTON_GHOST, 8u, "B: ghost", 8u},
        {VIVA_BUTTON_LINK, 9u, "B: link", 7u},
    };
    Content *c = (Content *)user;
    VivaLayoutArgs l;
    VivaStatus st;
    uint32_t clicked = 0;
    size_t i;

    for (i = 0; i < sizeof rows / sizeof rows[0]; i++) {
        l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT);
        l.width = 180.0f;
        l.height = 28.0f;
        if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
            return st;
        }
        st = viva_button_variant(c->call, ctx, rows[i].key, rows[i].variant, rows[i].label,
                                 rows[i].label_len, &clicked);
        if (st != VIVA_OK) {
            return st;
        }
        if (clicked) {
            c->clicks++;
            c->clicked_last_frame = 1u;
            (void)viva_request_redraw(c->call, c->owner, c->generation);
        }
    }
    return VIVA_OK;
}

static VivaStatus draw_button_variant_scene(Content *c, VivaCtx ctx) {
    VivaLayoutArgs l = new_layout(VIVA_LAYOUT_WIDTH | VIVA_LAYOUT_HEIGHT | VIVA_LAYOUT_GAP |
                                  VIVA_LAYOUT_PAD_TOP | VIVA_LAYOUT_PAD_RIGHT |
                                  VIVA_LAYOUT_PAD_BOTTOM | VIVA_LAYOUT_PAD_LEFT);
    VivaStatus st;
    l.width = 220.0f;
    l.height = 380.0f;
    l.gap = 4.0f;
    l.pad_top = 8.0f;
    l.pad_right = 8.0f;
    l.pad_bottom = 8.0f;
    l.pad_left = 8.0f;
    if ((st = viva_layout(c->call, ctx, &l)) != VIVA_OK) {
        return st;
    }
    return viva_column(c->call, ctx, 1, 0.0f, 4.0f, button_variant_children, c);
}

/* ---- status probes ------------------------------------------------------ */

static void run_content_probe(Content *c, VivaCtx ctx) {
    VivaParagraphArgs p;
    VivaIconArgs icon;
    VivaButtonVariantArgs bv;
    VivaPathCommand cmds[2];
    VivaStr str;
    VivaStatus st;
    uint32_t clicked = 0;
    int i = 0;

    /* 0: paragraph with a NULL argument */
    c->probe_status[i++] = viva_paragraph(c->call, ctx, NULL);

    /* 1: paragraph truncated below its struct size */
    p = new_paragraph(0u);
    p.size = (uint32_t)(sizeof p - 4);
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 2: paragraph with an unknown mask bit */
    p = new_paragraph(1u << 31);
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 3: negative font size */
    p = new_paragraph(VIVA_TEXT_FONT_SIZE);
    p.font_size = -1.0f;
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 4: NaN font size */
    p = new_paragraph(VIVA_TEXT_FONT_SIZE);
    p.font_size = (float)NAN;
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 5: weight past 1 */
    p = new_paragraph(VIVA_TEXT_WEIGHT);
    p.weight = 1.5f;
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 6: unknown semantic color token */
    p = new_paragraph(VIVA_TEXT_COLOR);
    p.color = semantic_color(VIVA_COLOR_TOKEN_MAX + 1u);
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 7: negative max_lines */
    p = new_paragraph(VIVA_TEXT_MAX_LINES);
    p.max_lines = -1;
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 8: NULL text pointer */
    p = new_paragraph(0u);
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 9: a valid paragraph consumes its pending layout and declares */
    {
        VivaLayoutArgs l = new_layout(VIVA_LAYOUT_WIDTH);
        l.width = 120.0f;
        (void)viva_layout(c->call, ctx, &l);
    }
    p = new_paragraph(VIVA_TEXT_FONT_SIZE | VIVA_TEXT_MAX_LINES);
    str = CONTENT_STR("T: probe");
    p.text = &str;
    p.font_size = 16.0f;
    p.max_lines = 2;
    c->probe_status[i++] = viva_paragraph(c->call, ctx, &p);

    /* 10: icon with a NULL argument */
    c->probe_status[i++] = viva_icon(c->call, ctx, NULL);

    /* 11: icon truncated below its struct size */
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)(sizeof icon - 8);
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 12: zero view box */
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 0.0f;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 13: NaN view box */
    icon = (VivaIconArgs){0};
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = (float)NAN;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 14: unknown cap */
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.cap = VIVA_CAP_SQUARE + 1u;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 15: unknown join */
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.join = VIVA_JOIN_BEVEL + 1u;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 16: unknown path command kind */
    cmds[0] = (VivaPathCommand){99u, 1.0f, 2.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.command_count = 1u;
    icon.commands = cmds;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 17: NaN coordinate */
    cmds[0] = (VivaPathCommand){VIVA_PATH_MOVE, (float)NAN, 2.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 18: commands pointer NULL with a nonzero count */
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.command_count = 1u;
    icon.commands = NULL;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 19: a valid icon declares */
    cmds[0] = (VivaPathCommand){VIVA_PATH_MOVE, 4.0f, 12.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    cmds[1] = (VivaPathCommand){VIVA_PATH_LINE, 20.0f, 4.0f, 0.0f, 0.0f, 0.0f, 0.0f};
    memset(&icon, 0, sizeof icon);
    icon.size = (uint32_t)sizeof icon;
    icon.view_box = 24.0f;
    icon.stroke = 2.0f;
    icon.cap = VIVA_CAP_ROUND;
    icon.join = VIVA_JOIN_ROUND;
    icon.command_count = 2u;
    icon.commands = cmds;
    c->probe_status[i++] = viva_icon(c->call, ctx, &icon);

    /* 20: button variant with a NULL argument */
    c->probe_status[i++] = c->call(ctx, VIVA_OP_BUTTON_VARIANT, NULL, &clicked);

    /* 21: button variant truncated below its struct size */
    memset(&bv, 0, sizeof bv);
    bv.size = (uint32_t)(sizeof bv - 8);
    c->probe_status[i++] = c->call(ctx, VIVA_OP_BUTTON_VARIANT, &bv, &clicked);

    /* 22: unknown variant */
    memset(&bv, 0, sizeof bv);
    bv.size = (uint32_t)sizeof bv;
    bv.key = 1u;
    bv.variant = VIVA_BUTTON_VARIANT_MAX + 1u;
    str = CONTENT_STR("B: probe");
    bv.label = &str;
    c->probe_status[i++] = c->call(ctx, VIVA_OP_BUTTON_VARIANT, &bv, &clicked);

    /* 23: NULL clicked output */
    bv.variant = VIVA_BUTTON_PRIMARY;
    c->probe_status[i++] = c->call(ctx, VIVA_OP_BUTTON_VARIANT, &bv, NULL);

    /* 24: NULL label */
    bv.label = NULL;
    c->probe_status[i++] = c->call(ctx, VIVA_OP_BUTTON_VARIANT, &bv, &clicked);

    /* 25: a valid button variant declares */
    st = viva_button_variant(c->call, ctx, 2u, VIVA_BUTTON_PRIMARY, "B: probe", 8u, &clicked);
    c->probe_status[i++] = st;
}

/* ---- plugin lifecycle --------------------------------------------------- */

static VivaStatus VIVA_CALL content_draw(VivaCtx ctx, void *instance) {
    Content *c = (Content *)instance;
    VivaStatus st;

    if (c == NULL || c->call == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->clicked_last_frame = 0;
    if (c->probe == 1u) {
        run_content_probe(c, ctx);
    }
    switch (c->scene) {
    case 1:
        st = draw_paragraph_scene(c, ctx);
        break;
    case 2:
        st = draw_icon_scene(c, ctx);
        break;
    case 3:
        st = draw_button_variant_scene(c, ctx);
        break;
    default:
        st = VIVA_OK;
        break;
    }
    return st;
}

static VivaStatus VIVA_CALL content_stop(void *instance) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    return VIVA_OK;
}

static VivaStatus VIVA_CALL content_destroy(void *instance) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    free(c);
    return VIVA_OK;
}

static VivaPlugin content_plugin;

VIVA_API VivaStatus VIVA_CALL viva_plugin_open(VivaCall call, uint64_t host_abi, uint64_t owner,
                                               uint64_t generation, const VivaPlugin **out_plugin,
                                               void **out_instance) {
    uint32_t major = (uint32_t)(host_abi & 0xffffu);
    uint32_t minor = (uint32_t)((host_abi >> 16) & 0xffffu);
    uint32_t build = (uint32_t)((host_abi >> 32) & 0xffffu);
    Content *c;

    if (call == NULL || out_plugin == NULL || out_instance == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    if (major != VIVA_ABI_MAJOR || minor != VIVA_ABI_MINOR || build != VIVA_BUILD_ID) {
        return VIVA_ERR_INCOMPATIBLE;
    }
    c = (Content *)calloc(1, sizeof *c);
    if (c == NULL) {
        return VIVA_ERR_INTERNAL;
    }
    c->call = call;
    c->owner = owner;
    c->generation = generation;
    content_plugin = (VivaPlugin){
        VIVA_ABI_MAJOR,
        VIVA_ABI_MINOR,
        (uint32_t)sizeof(VivaPlugin),
        VIVA_BUILD_ID,
        0u,
        content_draw,
        content_stop,
        content_destroy,
    };
    *out_plugin = &content_plugin;
    *out_instance = c;
    return VIVA_OK;
}

/* ---- host test controls ------------------------------------------------- */

VIVA_API VivaStatus VIVA_CALL viva_content_set_scene(void *instance, uint32_t scene) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->scene = scene;
    return viva_request_redraw(c->call, c->owner, c->generation);
}

VIVA_API VivaStatus VIVA_CALL viva_content_set_probe(void *instance, uint32_t probe) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return VIVA_ERR_INVALID_ARG;
    }
    c->probe = probe;
    memset(c->probe_status, 0, sizeof c->probe_status);
    return viva_request_redraw(c->call, c->owner, c->generation);
}

VIVA_API int32_t VIVA_CALL viva_content_probe_status(void *instance, uint32_t index) {
    Content *c = (Content *)instance;
    if (c == NULL || index >= CONTENT_PROBE_MAX) {
        return (int32_t)VIVA_ERR_INVALID_ARG;
    }
    return (int32_t)c->probe_status[index];
}

VIVA_API int32_t VIVA_CALL viva_content_clicks(void *instance) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return 0;
    }
    return (int32_t)c->clicks;
}

VIVA_API uint32_t VIVA_CALL viva_content_clicked_last(void *instance) {
    Content *c = (Content *)instance;
    if (c == NULL) {
        return 0u;
    }
    return c->clicked_last_frame;
}
