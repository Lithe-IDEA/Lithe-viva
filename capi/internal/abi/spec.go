// Package abi is the explicit whitelist of the experimental C ABI of issue
// #107. It names every operation, opcode, argument struct and stable field that
// is part of viva.h, together with its layout, ownership rule and callback
// lifetime. The generator in capi/internal/capigen type-checks the Go binding
// targets and emits the header, the dispatch switch and the layout assertions
// from this list. Nothing is frozen by scanning exported Go methods.
package abi

// Target names the Go binding an operation adapts. Package is an import path;
// Symbol is a function, or a type when Method is set. Params and Results are
// canonical go/types strings for the signature the whitelist expects.
type Target struct {
	Package string
	Symbol  string
	Method  string
	Params  []string
	Results []string
}

// Field is one stable field of a C ABI struct. CDecl is the complete C
// declaration without the trailing semicolon; GoName/GoType describe the
// mirror in package capi. Size and Align are in bytes for the supported 64-bit
// desktop targets.
type Field struct {
	Name      string
	CDecl     string
	GoName    string
	GoType    string
	Size      uint32
	Align     uint32
	Ownership string
	Doc       string
}

// Struct is one C ABI struct and its Go mirror. Size is the expected total
// size; the generator rejects a whitelist whose fields do not lay out to it.
type Struct struct {
	Name      string
	GoName    string
	Ownership string
	Doc       string
	Fields    []Field
	Size      uint32
}

// Op is one operation of the single host call entry. Args and Out name the C
// argument/result types; Dispatch is the hand-written handler expression the
// generated switch calls. Ownership and Callback record the lifetime rules the
// header documents and the tests enforce.
type Op struct {
	Name      string
	Const     string
	Code      uint32
	Args      string
	Out       string
	Ownership string
	Callback  string
	Dispatch  string
	Doc       string
	Target    Target
	// Targets lists every Go binding a grouped operation adapts. When it is
	// set, Target is not used.
	Targets []Target
}

// Const is one named numeric constant the header exposes to C plugins. GoName,
// when set, is the matching constant emitted into the generated Go file.
type Const struct {
	Name   string
	GoName string
	Value  uint32
	Doc    string
}

// Spec is the complete whitelist.
type Spec struct {
	Ops     []Op
	Structs []Struct
	Consts  []Const
}

// Whitelist is the single source of truth for the generated C ABI files.
// Adding an operation means adding it here, type-checking its Go binding and
// regenerating; the existing five operations were migrated from the hand
// written header and dispatch.
var Whitelist = Spec{
	Ops: []Op{
		{
			Name:      "Column",
			Const:     "VIVA_OP_COLUMN",
			Code:      1,
			Args:      "VivaBoxArgs",
			Ownership: "args, children and user are borrowed for the call only; the host never retains them",
			Callback:  "VivaChildren runs synchronously before the call returns; a failure still closes the container and restores the parent scope",
			Dispatch:  "apiBox(ctx, true, args, callerThread)",
			Doc:       "Declares a Column and runs its children callback synchronously when present.",
			Target: Target{
				Package: "github.com/vivaui/viva/ui",
				Symbol:  "Column",
				Results: []string{"github.com/vivaui/viva/ui.Box"},
			},
		},
		{
			Name:      "Row",
			Const:     "VIVA_OP_ROW",
			Code:      2,
			Args:      "VivaBoxArgs",
			Ownership: "args, children and user are borrowed for the call only; the host never retains them",
			Callback:  "VivaChildren runs synchronously before the call returns; a failure still closes the container and restores the parent scope",
			Dispatch:  "apiBox(ctx, false, args, callerThread)",
			Doc:       "Declares a Row and runs its children callback synchronously when present.",
			Target: Target{
				Package: "github.com/vivaui/viva/ui",
				Symbol:  "Row",
				Results: []string{"github.com/vivaui/viva/ui.Box"},
			},
		},
		{
			Name:      "Text",
			Const:     "VIVA_OP_TEXT",
			Code:      3,
			Args:      "VivaTextArgs",
			Ownership: "the VivaStr span and its bytes are copied during the call; key is reserved and ignored",
			Callback:  "none",
			Dispatch:  "apiText(ctx, args, callerThread)",
			Doc:       "Declares a leaf Text from a borrowed UTF-8 span.",
			Target: Target{
				Package: "github.com/vivaui/viva/ui",
				Symbol:  "Text",
				Params:  []string{"string"},
				Results: []string{"github.com/vivaui/viva/ui.Box"},
			},
		},
		{
			Name:      "Button",
			Const:     "VIVA_OP_BUTTON",
			Code:      4,
			Args:      "VivaButtonArgs",
			Out:       "uint32_t *",
			Ownership: "the label span is copied during the call; out is written only on success",
			Callback:  "none",
			Dispatch:  "apiButton(ctx, args, out, callerThread)",
			Doc:       "Declares a Button and writes whether it was clicked in this frame.",
			Target: Target{
				Package: "github.com/vivaui/viva/ui",
				Symbol:  "Button",
				Params:  []string{"string"},
				Results: []string{"github.com/vivaui/viva/ui.Box"},
			},
		},
		{
			Name:      "Redraw",
			Const:     "VIVA_OP_REDRAW",
			Code:      5,
			Args:      "VivaRedrawArgs",
			Ownership: "owner and generation are values; no borrowed pointer is kept, safe from any thread",
			Callback:  "none",
			Dispatch:  "apiRedraw(args)",
			Doc:       "Requests a redraw for an owner and lifecycle generation.",
			Target: Target{
				Package: "github.com/vivaui/viva/capi",
				Symbol:  "Instance",
				Method:  "Invalidate",
			},
		},
		{
			Name:      "Layout",
			Const:     "VIVA_OP_LAYOUT",
			Code:      6,
			Args:      "VivaLayoutArgs",
			Ownership: "args and every masked value are borrowed for the call only; the host copies them into the scope's pending layout",
			Callback:  "none; applies as one group to the next element declared in the same scope, and a pending layout left by a callback is rejected",
			Dispatch:  "apiLayout(ctx, args, callerThread)",
			Doc:       "Sets a grouped layout for the next element declared in the current scope.",
			Targets: []Target{
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Width", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Height", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "MinWidth", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "MaxWidth", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "MinHeight", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "MaxHeight", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Basis", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Grow", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Shrink", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Gap", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "PadSides", Params: []string{"float32", "float32", "float32", "float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Items", Params: []string{"github.com/vivaui/viva/base.Align"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Justify", Params: []string{"github.com/vivaui/viva/base.Align"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Self", Params: []string{"github.com/vivaui/viva/base.Align"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Clip", Results: []string{"github.com/vivaui/viva/base.Box"}},
			},
		},
		{
			Name:      "Style",
			Const:     "VIVA_OP_STYLE",
			Code:      7,
			Args:      "VivaStyleArgs",
			Ownership: "args and every masked color are borrowed for the call only; resolved colors are copied into the scope's pending style",
			Callback:  "none; applies as one group to the next element declared in the same scope, and a pending style left by a callback is rejected",
			Dispatch:  "apiStyle(ctx, args, callerThread)",
			Doc:       "Sets a grouped style for the next element declared in the current scope.",
			Targets: []Target{
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Background", Params: []string{"github.com/vivaui/viva/base.Color"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Color", Params: []string{"github.com/vivaui/viva/base.Color"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Border", Params: []string{"float32", "github.com/vivaui/viva/base.Color"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
				{Package: "github.com/vivaui/viva/base", Symbol: "Box", Method: "Radius", Params: []string{"float32"}, Results: []string{"github.com/vivaui/viva/base.Box"}},
			},
		},
	},
	Structs: []Struct{
		{
			Name:      "VivaStr",
			GoName:    "strC",
			Ownership: "data is borrowed for the call only; the host copies the bytes it keeps",
			Doc:       "A borrowed UTF-8 span; len excludes any terminator.",
			Size:      16,
			Fields: []Field{
				{
					Name:      "data",
					CDecl:     "const char *data",
					GoName:    "Data",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "borrowed for the call only",
					Doc:       "UTF-8 bytes owned by the plugin",
				},
				{
					Name:      "len",
					CDecl:     "uint32_t len",
					GoName:    "Len",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value",
					Doc:       "byte length, excluding any terminator",
				},
				{
					Name:      "reserved",
					CDecl:     "uint32_t reserved",
					GoName:    "Reserved",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "must be zero",
					Doc:       "reserved for future use",
				},
			},
		},
		{
			Name:      "VivaBoxArgs",
			GoName:    "boxArgsC",
			Ownership: "all fields are borrowed for the call only; children and user are never retained",
			Doc:       "Arguments of VIVA_OP_COLUMN and VIVA_OP_ROW.",
			Size:      32,
			Fields: []Field{
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaBoxArgs)",
					Doc:       "sizeof(VivaBoxArgs)",
				},
				{
					Name:      "key",
					CDecl:     "uint32_t key",
					GoName:    "Key",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; unique among the parent scope's children",
					Doc:       "stable key among the parent scope's children",
				},
				{
					Name:      "grow",
					CDecl:     "float grow",
					GoName:    "Grow",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative",
					Doc:       "growth weight",
				},
				{
					Name:      "gap",
					CDecl:     "float gap",
					GoName:    "Gap",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative",
					Doc:       "gap between children",
				},
				{
					Name:      "children",
					CDecl:     "VivaChildren children",
					GoName:    "Children",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "borrowed synchronously for this call only; may be NULL",
					Doc:       "synchronous children callback, or NULL",
				},
				{
					Name:      "user",
					CDecl:     "void *user",
					GoName:    "User",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "borrowed synchronously for this call only; never retained",
					Doc:       "opaque pointer passed to children",
				},
			},
		},
		{
			Name:      "VivaTextArgs",
			GoName:    "textArgsC",
			Ownership: "text is a borrowed VivaStr pointer; the host copies the bytes during the call",
			Doc:       "Arguments of VIVA_OP_TEXT.",
			Size:      16,
			Fields: []Field{
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaTextArgs)",
					Doc:       "sizeof(VivaTextArgs)",
				},
				{
					Name:      "key",
					CDecl:     "uint32_t key",
					GoName:    "Key",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "reserved and ignored; Text has no identity in Viva",
					Doc:       "reserved and ignored; Text has no identity in Viva",
				},
				{
					Name:      "text",
					CDecl:     "const VivaStr *text",
					GoName:    "Text",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "borrowed for the call only; host copies the bytes",
					Doc:       "borrowed UTF-8 span",
				},
			},
		},
		{
			Name:      "VivaButtonArgs",
			GoName:    "buttonArgsC",
			Ownership: "label is a borrowed VivaStr pointer; the host copies the bytes during the call",
			Doc:       "Arguments of VIVA_OP_BUTTON.",
			Size:      16,
			Fields: []Field{
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaButtonArgs)",
					Doc:       "sizeof(VivaButtonArgs)",
				},
				{
					Name:      "key",
					CDecl:     "uint32_t key",
					GoName:    "Key",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; unique among the parent scope's children",
					Doc:       "stable key among the parent scope's children",
				},
				{
					Name:      "label",
					CDecl:     "const VivaStr *label",
					GoName:    "Label",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "borrowed for the call only; host copies the bytes",
					Doc:       "borrowed UTF-8 span",
				},
			},
		},
		{
			Name:      "VivaRedrawArgs",
			GoName:    "redrawArgsC",
			Ownership: "owner and generation are values; safe to call from any thread with ctx == 0",
			Doc:       "Arguments of VIVA_OP_REDRAW.",
			Size:      24,
			Fields: []Field{
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaRedrawArgs)",
					Doc:       "sizeof(VivaRedrawArgs)",
				},
				{
					Name:      "reserved",
					CDecl:     "uint32_t reserved",
					GoName:    "Reserved",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "must be zero",
					Doc:       "reserved",
				},
				{
					Name:      "owner",
					CDecl:     "uint64_t owner",
					GoName:    "Owner",
					GoType:    "uint64",
					Size:      8,
					Align:     8,
					Ownership: "value; the stable token given to viva_plugin_open",
					Doc:       "stable owner token",
				},
				{
					Name:      "generation",
					CDecl:     "uint64_t generation",
					GoName:    "Generation",
					GoType:    "uint64",
					Size:      8,
					Align:     8,
					Ownership: "value; the generation given to viva_plugin_open",
					Doc:       "lifecycle generation",
				},
			},
		},
		{
			Name:      "VivaLayoutArgs",
			GoName:    "layoutArgsC",
			Ownership: "args and every masked value are borrowed for the call only; the host copies them into the scope's pending layout",
			Doc:       "Arguments of VIVA_OP_LAYOUT. mask selects which fields are set; an unset field keeps the element's default, while a set field with 0 is an explicit zero.",
			Size:      80,
			Fields: []Field{
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaLayoutArgs)",
					Doc:       "sizeof(VivaLayoutArgs)",
				},
				{
					Name:      "mask",
					CDecl:     "uint32_t mask",
					GoName:    "Mask",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; bits outside VIVA_LAYOUT_MASK_ALL are rejected",
					Doc:       "which layout fields are set; distinguishes absent from explicit zero",
				},
				{
					Name:      "width",
					CDecl:     "float width",
					GoName:    "Width",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_WIDTH is set",
					Doc:       "width in logical pixels",
				},
				{
					Name:      "height",
					CDecl:     "float height",
					GoName:    "Height",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_HEIGHT is set",
					Doc:       "height in logical pixels",
				},
				{
					Name:      "min_width",
					CDecl:     "float min_width",
					GoName:    "MinWidth",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_MIN_WIDTH is set",
					Doc:       "minimum width in logical pixels",
				},
				{
					Name:      "max_width",
					CDecl:     "float max_width",
					GoName:    "MaxWidth",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_MAX_WIDTH is set",
					Doc:       "maximum width in logical pixels",
				},
				{
					Name:      "min_height",
					CDecl:     "float min_height",
					GoName:    "MinHeight",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_MIN_HEIGHT is set",
					Doc:       "minimum height in logical pixels",
				},
				{
					Name:      "max_height",
					CDecl:     "float max_height",
					GoName:    "MaxHeight",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_MAX_HEIGHT is set",
					Doc:       "maximum height in logical pixels",
				},
				{
					Name:      "basis",
					CDecl:     "float basis",
					GoName:    "Basis",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and non-negative when VIVA_LAYOUT_BASIS is set",
					Doc:       "flex basis in logical pixels",
				},
				{
					Name:      "grow",
					CDecl:     "float grow",
					GoName:    "Grow",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 1000 when VIVA_LAYOUT_GROW is set",
					Doc:       "flex grow weight",
				},
				{
					Name:      "shrink",
					CDecl:     "float shrink",
					GoName:    "Shrink",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 1000 when VIVA_LAYOUT_SHRINK is set",
					Doc:       "flex shrink weight",
				},
				{
					Name:      "gap",
					CDecl:     "float gap",
					GoName:    "Gap",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 10000 when VIVA_LAYOUT_GAP is set",
					Doc:       "gap between children",
				},
				{
					Name:      "pad_top",
					CDecl:     "float pad_top",
					GoName:    "PadTop",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 10000 when VIVA_LAYOUT_PAD_TOP is set",
					Doc:       "top padding",
				},
				{
					Name:      "pad_right",
					CDecl:     "float pad_right",
					GoName:    "PadRight",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 10000 when VIVA_LAYOUT_PAD_RIGHT is set",
					Doc:       "right padding",
				},
				{
					Name:      "pad_bottom",
					CDecl:     "float pad_bottom",
					GoName:    "PadBottom",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 10000 when VIVA_LAYOUT_PAD_BOTTOM is set",
					Doc:       "bottom padding",
				},
				{
					Name:      "pad_left",
					CDecl:     "float pad_left",
					GoName:    "PadLeft",
					GoType:    "float32",
					Size:      4,
					Align:     4,
					Ownership: "value; finite and between 0 and 10000 when VIVA_LAYOUT_PAD_LEFT is set",
					Doc:       "left padding",
				},
				{
					Name:      "items",
					CDecl:     "uint32_t items",
					GoName:    "Items",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; one of VIVA_ALIGN_* when VIVA_LAYOUT_ITEMS is set",
					Doc:       "cross-axis alignment of children",
				},
				{
					Name:      "justify",
					CDecl:     "uint32_t justify",
					GoName:    "Justify",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; VIVA_ALIGN_AUTO/START/CENTER/END/BETWEEN when VIVA_LAYOUT_JUSTIFY is set",
					Doc:       "main-axis alignment of children",
				},
				{
					Name:      "self",
					CDecl:     "uint32_t self",
					GoName:    "Self",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; one of VIVA_ALIGN_* when VIVA_LAYOUT_SELF is set",
					Doc:       "alignment of this element in its parent",
				},
				{
					Name:      "clip",
					CDecl:     "uint32_t clip",
					GoName:    "Clip",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; 0 or 1 when VIVA_LAYOUT_CLIP is set",
					Doc:       "nonzero clips painted content to the element rectangle",
				},
			},
		},
		{
			Name:      "VivaColor",
			GoName:    "colorC",
			Ownership: "value; r/g/b/a are 8-bit channels used when token is VIVA_COLOR_LITERAL, otherwise token names a semantic theme color",
			Doc:       "A color in VivaStyleArgs: literal RGBA8 when token is VIVA_COLOR_LITERAL, or a semantic theme token when token is nonzero.",
			Size:      8,
			Fields: []Field{
				{Name: "r", CDecl: "uint8_t r", GoName: "R", GoType: "uint8", Size: 1, Align: 1, Ownership: "value; red channel when token is zero", Doc: "red channel"},
				{Name: "g", CDecl: "uint8_t g", GoName: "G", GoType: "uint8", Size: 1, Align: 1, Ownership: "value; green channel when token is zero", Doc: "green channel"},
				{Name: "b", CDecl: "uint8_t b", GoName: "B", GoType: "uint8", Size: 1, Align: 1, Ownership: "value; blue channel when token is zero", Doc: "blue channel"},
				{Name: "a", CDecl: "uint8_t a", GoName: "A", GoType: "uint8", Size: 1, Align: 1, Ownership: "value; alpha channel 0..255 when token is zero", Doc: "alpha channel"},
				{Name: "token", CDecl: "uint32_t token", GoName: "Token", GoType: "uint32", Size: 4, Align: 4, Ownership: "value; VIVA_COLOR_LITERAL or a VIVA_COLOR_* semantic token", Doc: "semantic theme token, or VIVA_COLOR_LITERAL"},
			},
		},
		{
			Name:      "VivaStyleArgs",
			GoName:    "styleArgsC",
			Ownership: "args and every masked color are borrowed for the call only; resolved colors are copied into the scope's pending style",
			Doc:       "Arguments of VIVA_OP_STYLE. mask selects which fields are set; an unset field keeps the element's default, while a set field with 0 is an explicit zero.",
			Size:      40,
			Fields: []Field{
				{Name: "size", CDecl: "uint32_t size", GoName: "Size", GoType: "uint32", Size: 4, Align: 4, Ownership: "caller sets sizeof(VivaStyleArgs)", Doc: "sizeof(VivaStyleArgs)"},
				{Name: "mask", CDecl: "uint32_t mask", GoName: "Mask", GoType: "uint32", Size: 4, Align: 4, Ownership: "value; bits outside VIVA_STYLE_MASK_ALL are rejected", Doc: "which style fields are set"},
				{Name: "background", CDecl: "VivaColor background", GoName: "Background", GoType: "colorC", Size: 8, Align: 4, Ownership: "value; used when VIVA_STYLE_BACKGROUND is set", Doc: "background color"},
				{Name: "foreground", CDecl: "VivaColor foreground", GoName: "Foreground", GoType: "colorC", Size: 8, Align: 4, Ownership: "value; used when VIVA_STYLE_FOREGROUND is set", Doc: "foreground text color"},
				{Name: "border_color", CDecl: "VivaColor border_color", GoName: "BorderColor", GoType: "colorC", Size: 8, Align: 4, Ownership: "value; used when VIVA_STYLE_BORDER_COLOR is set", Doc: "border color"},
				{Name: "border_width", CDecl: "float border_width", GoName: "BorderWidth", GoType: "float32", Size: 4, Align: 4, Ownership: "value; finite and between 0 and 1000 when VIVA_STYLE_BORDER_WIDTH is set", Doc: "border width in logical pixels"},
				{Name: "radius", CDecl: "float radius", GoName: "Radius", GoType: "float32", Size: 4, Align: 4, Ownership: "value; finite and between 0 and 10000 when VIVA_STYLE_RADIUS is set", Doc: "corner radius in logical pixels"},
			},
		},
		{
			Name:      "VivaPlugin",
			GoName:    "pluginTableC",
			Ownership: "the table stays in the plugin's memory until destroy; the host never copies it",
			Doc:       "What a plugin returns from viva_plugin_open.",
			Size:      48,
			Fields: []Field{
				{
					Name:      "major",
					CDecl:     "uint32_t major",
					GoName:    "Major",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; must match the host ABI major",
					Doc:       "ABI major",
				},
				{
					Name:      "minor",
					CDecl:     "uint32_t minor",
					GoName:    "Minor",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; must match the host ABI minor",
					Doc:       "ABI minor",
				},
				{
					Name:      "size",
					CDecl:     "uint32_t size",
					GoName:    "Size",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "caller sets sizeof(VivaPlugin); must cover the required prefix",
					Doc:       "sizeof(VivaPlugin)",
				},
				{
					Name:      "reserved",
					CDecl:     "uint32_t reserved",
					GoName:    "Reserved",
					GoType:    "uint32",
					Size:      4,
					Align:     4,
					Ownership: "value; must equal VIVA_BUILD_ID",
					Doc:       "build id",
				},
				{
					Name:      "features",
					CDecl:     "uint64_t features",
					GoName:    "Features",
					GoType:    "uint64",
					Size:      8,
					Align:     8,
					Ownership: "value; host features this plugin requires",
					Doc:       "required host features",
				},
				{
					Name:      "draw",
					CDecl:     "VivaStatus (VIVA_CALL *draw)(VivaCtx ctx, void *instance)",
					GoName:    "Draw",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "required callback; called on the UI thread during a draw lease",
					Doc:       "draw callback",
				},
				{
					Name:      "stop",
					CDecl:     "VivaStatus (VIVA_CALL *stop)(void *instance)",
					GoName:    "Stop",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "required callback; called after in-flight calls drain, before destroy",
					Doc:       "stop callback",
				},
				{
					Name:      "destroy",
					CDecl:     "VivaStatus (VIVA_CALL *destroy)(void *instance)",
					GoName:    "Destroy",
					GoType:    "uintptr",
					Size:      8,
					Align:     8,
					Ownership: "required callback; called after stop, releases the instance",
					Doc:       "destroy callback",
				},
			},
		},
	},
	Consts: []Const{
		{Name: "VIVA_LAYOUT_WIDTH", GoName: "layoutMaskWidth", Value: 1 << 0, Doc: "width in logical pixels"},
		{Name: "VIVA_LAYOUT_HEIGHT", GoName: "layoutMaskHeight", Value: 1 << 1, Doc: "height in logical pixels"},
		{Name: "VIVA_LAYOUT_MIN_WIDTH", GoName: "layoutMaskMinWidth", Value: 1 << 2, Doc: "minimum width in logical pixels"},
		{Name: "VIVA_LAYOUT_MAX_WIDTH", GoName: "layoutMaskMaxWidth", Value: 1 << 3, Doc: "maximum width in logical pixels"},
		{Name: "VIVA_LAYOUT_MIN_HEIGHT", GoName: "layoutMaskMinHeight", Value: 1 << 4, Doc: "minimum height in logical pixels"},
		{Name: "VIVA_LAYOUT_MAX_HEIGHT", GoName: "layoutMaskMaxHeight", Value: 1 << 5, Doc: "maximum height in logical pixels"},
		{Name: "VIVA_LAYOUT_BASIS", GoName: "layoutMaskBasis", Value: 1 << 6, Doc: "flex basis in logical pixels"},
		{Name: "VIVA_LAYOUT_GROW", GoName: "layoutMaskGrow", Value: 1 << 7, Doc: "flex grow weight"},
		{Name: "VIVA_LAYOUT_SHRINK", GoName: "layoutMaskShrink", Value: 1 << 8, Doc: "flex shrink weight"},
		{Name: "VIVA_LAYOUT_GAP", GoName: "layoutMaskGap", Value: 1 << 9, Doc: "gap between children"},
		{Name: "VIVA_LAYOUT_PAD_TOP", GoName: "layoutMaskPadTop", Value: 1 << 10, Doc: "top padding"},
		{Name: "VIVA_LAYOUT_PAD_RIGHT", GoName: "layoutMaskPadRight", Value: 1 << 11, Doc: "right padding"},
		{Name: "VIVA_LAYOUT_PAD_BOTTOM", GoName: "layoutMaskPadBottom", Value: 1 << 12, Doc: "bottom padding"},
		{Name: "VIVA_LAYOUT_PAD_LEFT", GoName: "layoutMaskPadLeft", Value: 1 << 13, Doc: "left padding"},
		{Name: "VIVA_LAYOUT_ITEMS", GoName: "layoutMaskItems", Value: 1 << 14, Doc: "cross-axis alignment of children"},
		{Name: "VIVA_LAYOUT_JUSTIFY", GoName: "layoutMaskJustify", Value: 1 << 15, Doc: "main-axis alignment of children"},
		{Name: "VIVA_LAYOUT_SELF", GoName: "layoutMaskSelf", Value: 1 << 16, Doc: "alignment of this element in its parent"},
		{Name: "VIVA_LAYOUT_CLIP", GoName: "layoutMaskClip", Value: 1 << 17, Doc: "clip painted content to the element rectangle"},
		{Name: "VIVA_LAYOUT_MASK_ALL", GoName: "layoutMaskAll", Value: (1 << 18) - 1, Doc: "every layout field"},
		{Name: "VIVA_ALIGN_AUTO", Value: 0, Doc: "container default"},
		{Name: "VIVA_ALIGN_START", Value: 1, Doc: "start edge"},
		{Name: "VIVA_ALIGN_CENTER", Value: 2, Doc: "centered"},
		{Name: "VIVA_ALIGN_END", Value: 3, Doc: "end edge"},
		{Name: "VIVA_ALIGN_BASELINE", Value: 4, Doc: "first text baseline"},
		{Name: "VIVA_ALIGN_STRETCH", Value: 5, Doc: "fill the cross axis"},
		{Name: "VIVA_ALIGN_BETWEEN", Value: 6, Doc: "space between children"},
		{Name: "VIVA_STYLE_BACKGROUND", GoName: "styleMaskBackground", Value: 1 << 0, Doc: "background color"},
		{Name: "VIVA_STYLE_FOREGROUND", GoName: "styleMaskForeground", Value: 1 << 1, Doc: "foreground text color"},
		{Name: "VIVA_STYLE_BORDER_WIDTH", GoName: "styleMaskBorderWidth", Value: 1 << 2, Doc: "border width"},
		{Name: "VIVA_STYLE_BORDER_COLOR", GoName: "styleMaskBorderColor", Value: 1 << 3, Doc: "border color"},
		{Name: "VIVA_STYLE_RADIUS", GoName: "styleMaskRadius", Value: 1 << 4, Doc: "corner radius"},
		{Name: "VIVA_STYLE_MASK_ALL", GoName: "styleMaskAll", Value: (1 << 5) - 1, Doc: "every style field"},
		{Name: "VIVA_COLOR_LITERAL", Value: 0, Doc: "literal RGBA8 color in r/g/b/a"},
		{Name: "VIVA_COLOR_BACKGROUND", Value: 1, Doc: "theme Background"},
		{Name: "VIVA_COLOR_FOREGROUND", Value: 2, Doc: "theme Foreground"},
		{Name: "VIVA_COLOR_CARD", Value: 3, Doc: "theme Card"},
		{Name: "VIVA_COLOR_CARD_FOREGROUND", Value: 4, Doc: "theme CardForeground"},
		{Name: "VIVA_COLOR_CARD_ELEVATED", Value: 5, Doc: "theme CardElevated"},
		{Name: "VIVA_COLOR_POPOVER", Value: 6, Doc: "theme Popover"},
		{Name: "VIVA_COLOR_POPOVER_FOREGROUND", Value: 7, Doc: "theme PopoverForeground"},
		{Name: "VIVA_COLOR_MUTED", Value: 8, Doc: "theme Muted"},
		{Name: "VIVA_COLOR_MUTED_FOREGROUND", Value: 9, Doc: "theme MutedForeground"},
		{Name: "VIVA_COLOR_BORDER", Value: 10, Doc: "theme Border"},
		{Name: "VIVA_COLOR_HOVER", Value: 11, Doc: "theme Hover"},
		{Name: "VIVA_COLOR_INPUT", Value: 12, Doc: "theme Input"},
		{Name: "VIVA_COLOR_PRIMARY", Value: 13, Doc: "theme Primary"},
		{Name: "VIVA_COLOR_PRIMARY_FOREGROUND", Value: 14, Doc: "theme PrimaryForeground"},
		{Name: "VIVA_COLOR_SECONDARY", Value: 15, Doc: "theme Secondary"},
		{Name: "VIVA_COLOR_SECONDARY_FOREGROUND", Value: 16, Doc: "theme SecondaryForeground"},
		{Name: "VIVA_COLOR_ACCENT", Value: 17, Doc: "theme Accent"},
		{Name: "VIVA_COLOR_ACCENT_FOREGROUND", Value: 18, Doc: "theme AccentForeground"},
		{Name: "VIVA_COLOR_RING", Value: 19, Doc: "theme Ring"},
		{Name: "VIVA_COLOR_SUCCESS", Value: 20, Doc: "theme Success"},
		{Name: "VIVA_COLOR_DANGER", Value: 21, Doc: "theme Danger"},
		{Name: "VIVA_COLOR_DANGER_FOREGROUND", Value: 22, Doc: "theme DangerForeground"},
		{Name: "VIVA_COLOR_WARNING", Value: 23, Doc: "theme Warning"},
		{Name: "VIVA_COLOR_INFO", Value: 24, Doc: "theme Info"},
		{Name: "VIVA_COLOR_TOKEN_MAX", GoName: "colorTokenMax", Value: 24, Doc: "highest semantic color token"},
	},
}
