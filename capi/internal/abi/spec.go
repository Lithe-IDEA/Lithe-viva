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
}

// Spec is the complete whitelist.
type Spec struct {
	Ops     []Op
	Structs []Struct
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
}
