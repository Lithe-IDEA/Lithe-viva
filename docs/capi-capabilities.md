# C ABI capability matrix and roadmap

This document is the inventory and capability matrix for the optional
in-process C ABI proposed in [issue #107](https://github.com/Lithe-IDEA/Lithe-viva/issues/107).
It records what the public Go UI surface is on `main`, how each capability would
be reached from C, what the pending experimental `capi` baseline already has,
and where the gaps are. It is a repository document, not user documentation and
not a published compatibility promise.

## Two baselines

The two trees this matrix compares are deliberately kept separate:

| Tree | State | What it contains |
| --- | --- | --- |
| `main` at `c9827fb` (`c9827fbd85beee288684761426c92ef7886bbe2d`) | The baseline counted here | The Go framework: `ui`, `base`, `gfx`, `app`, `window`, `keymap`, `components`, and the rest. It has **no `capi` package and no `viva.h`**. |
| Pending `feat/experimental-capi-107` initial version | Not on `main`; reviewed as the starting point for #107 | An untracked `capi/` package with `viva.h`, five operations (`Column`, `Row`, `Text`, `Button`, `Redraw`), synchronous `children` callbacks, `MemoOn` mounting, disable/enable, `purego` by default and `capi_cgo` behind a build tag, status codes and per-frame limits, and a C test client. Its `capi/ROADMAP.md` records macOS arm64 acceptance of both backends and cross-compilation only for Windows/Linux amd64. |

Unless a row explicitly says "pending initial capi", a status describes that
pending initial version. Nothing in this document makes the pending package part
of `main`, and no framework code or generator is added by this change. The
batch numbers refer to the delivery batches in the pending roadmap; they are
planning labels, not shipped behaviour. The GitHub PR panel named in issue #107
is one motivating consumer, not a framework requirement: every entry here is a
generic UI capability, and no GitHub-specific control, field or name branch is
proposed.

## Counting method and scope

Counts are taken from the Go source at the `main` commit above, using a Go AST
scan (`go/parser`) over **non-test `.go` files**. The scan counts:

- exported package-level functions, including generic functions;
- exported type declarations, including aliases and declarations inside
  `type (...)` groups;
- exported methods, grouped by receiver type.

The two headline counts are also reproducible with shell filters:

```sh
grep -h '^func [A-Z]' $(ls ui/*.go | grep -v _test.go) | wc -l
# 122

grep -hE '^func \((b|x) Box\) [A-Z]' $(ls base/*.go | grep -v _test.go) | wc -l
# 256
```

The `Box` count is 253 methods with receiver `b Box` plus the three
`GetF`/`GetI`/`GetGen` methods with receiver `x Box` in
[base/accessors.go](../base/accessors.go). Counting only `b Box` gives 253, not
256. Those three accessors are exported for Go's styled painting layer and are
marked **not applicable** to the C ABI below.

| Package surface on `main` | Non-test files | Exported funcs | Exported types | Exported methods | Notes |
| --- | ---: | ---: | ---: | ---: | --- |
| `ui` (root) | 44 | 122 | 145 | 257 | 140 of the 145 types are aliases re-exported from `base`/`gfx`; 5 are defined in `ui` (`AccordionItem`, `AccordionState`, `CollapsibleState` structs; `AccordionStyle`, `BubbleVariant` other). The one non-`Box` method is `AccordionState.IsOpen`. 94 of the 122 functions live in [ui/facade.go](../ui/facade.go). |
| `ui` subpackages (64 directories) | 82 | 103 | 190 | 471 | Separate packages such as `ui/chart`, `ui/video`, `ui/markdown`, `ui/codeeditor`; not included in the 122 + 256 candidate count. |
| `base` | 149 | 143 | 171 | 1476 | The implementation layer. 113 of its 143 functions share a name with `ui`; 30 are `base`-only painting, measurement and frame helpers. 256 methods are on `Box`; the rest are on `Frame` (131), `Page` (126), `MenuItems` (48), `Extra` (40), `ScrollState` (40), `TreeState` (31), `ComboState` (30), `Widgets` (30), `ColorPickerState` (27), `TableState` (25) and other types. |
| `gfx` | 58 | 61 | 125 | 375 | Geometry, colours, theme, text interfaces, input event types and drawing. `Canvas` alone has 250 methods; `Tree` 16, `PathBuilder` 9, `Rect` 9, `Theme` 8, `Metrics` 6, `Surface` 6. |
| `app` | 221 | 109 | 100 | 252 | Window/application host, clipboard, dialogs, notifications, web views, fonts, schemes and driver. `Driver` has 93 methods (the test/headless driver), `Window` 24, `Application` 18, `WebView` 18, `ContentWindow` 12, `StatusItem` 6. [app/capabilities.go](../app/capabilities.go) declares 44 `Capability` constants. |
| `window` | 4 | 0 | 11 | 2 | Host contracts shared by the platform loop and pages: `Invalidator`, `Clipboard`, `TextInput`, `Appearance`, `TextEvent`, `TextRange` and related types. |
| `keymap` | 7 | 4 | 2 | 13 | `Chord` and `Table`; four package functions (`FromEvent`, `FromPointer`, `NewTable`, `Parse`). |
| `components` | 102 | 221 | 410 | 585 | Look recipes painted into `gfx.Canvas`; `components` does not import `ui` ([maintaining-controls.md](maintaining-controls.md)). Not included in the 122 + 256 candidate count. |
| `internal/semantic` | 2 | 0 | 1 | 0 | Platform-neutral `Role` type only; the semantic tree itself is built through `base`/`gfx.Role` and `app/accessibility.go`. |

### Avoiding `ui`/`base` double counting

The matrix counts a capability **once**, at the public page surface where it is
used:

- The 122 `ui` functions and 256 `Box` methods are the candidate page-author
  vocabulary. `ui` forwards 113 of the same names to `base`; those are the same
  capabilities, not two entries.
- `base`'s remaining 30 functions and its methods on `Frame`, `Page`, `Extra`
  and other types are the implementation and painting layer. They are recorded
  as supporting surface where they matter (for example `InstallPainters`,
  `ViewOf`, `WidgetsOf`, `TableCellBounds`), but they are not added to the
  122 + 256 total.
- `gfx`, `app`, `window`, `keymap`, the 64 `ui` subpackages and `components` are
  counted in their own package row once. Their APIs are referenced by domain
  below; they are not folded into the `ui` total.
- The three `Box` accessors `GetF`, `GetI`, `GetGen` and `Box.N()` are Go
  internal bridges for painting. They are counted in the 256 because they are
  exported methods on `Box`, but marked not applicable rather than exposed to C.

### Domain classification

Every one of the 122 `ui` functions and 256 `Box` methods is assigned to
exactly one primary domain below. The complete name lists are in
[Appendix A](#appendix-a-public-ui-inventory-by-domain); the counts sum to
122 and 256.

| Domain | `ui` funcs | `Box` methods |
| --- | ---: | ---: |
| Layout and containers | 10 | 55 |
| Text, content and indicators | 12 | 29 |
| Controls and form inputs | 41 | 53 |
| Overlays, menus and popups | 12 | 17 |
| Scrolling and virtualization | 4 | 17 |
| Data views (Tree and Table) | 3 | 4 |
| Custom layout, drawing and parts | 3 | 10 |
| Identity, state and lifecycle | 20 | 5 |
| Focus, keyboard, pointer and events | 3 | 15 |
| Styling, theme and responsive | 8 | 41 |
| Drag and drop | 2 | 3 |
| Resources and media | 1 | 1 |
| Semantics and accessibility | 0 | 4 |
| Window and platform boundary | 3 | 2 |
| **Total** | **122** | **256** |

Status words used in the matrix:

- **covered** — present in the pending initial capi with a named test for that
  shape.
- **partial** — a narrow part exists or is inherited through native controls,
  but important operations, attributes or tests are missing.
- **missing** — absent from the pending initial capi; assigned to a target batch.
- **host-owned** — belongs to the application or host runtime, not to the
  framework ABI.
- **not applicable** — a Go-internal or incompatible surface that should not be
  frozen into the ABI.

## Summary matrix

### Coverage and correspondence

| Domain | Pending initial capi | Reason / gap | Target batch and correspondence |
| --- | --- | --- | --- |
| Layout and containers | partial | Only `Column`/`Row` with `key`, `grow`, `gap` and synchronous `children`; no other container or layout attribute. | Batch 03 first (sizes, alignment, spacing, clipping, defaults vs zero), then 06/07/08/10 for scroll/list/tree/table/popup containers. Declare elements on the borrowed context; one size-prefixed argument struct per declaration; composite attributes in one call; stable keys scoped by instance, mount and parent. |
| Text, content and indicators | partial | `Text` only, with copied UTF-8 and per-string/per-frame budgets; no wrapping, styling, icons, images, indicators or text selection. | Batch 04. Copy borrowed UTF-8 during the call; text shaping, theme and scale stay host-owned; icons/images/fonts become generation-tagged resource handles with release points; leaves are host-painted. |
| Controls and form inputs | partial | `Button` only (label + clicked out); no stateful choice, select, slider, field, IME, validation or clipboard surface. | Batches 04, 05 and 09. Plugin owns its data; host owns control state handles and returns events during declaration or through revocable registrations; IME/clipboard stay on the host path. |
| Overlays, menus and popups | missing | No dialog, drawer, menu, popover, tooltip, overlay or toast operation. | Batch 10 (with 04/09 where a control owns its popup). Host owns overlay layers, focus trap, outside-click/Escape dismissal and popup placement; anchors are element keys or rects, never Go `Box` values. |
| Scrolling and virtualization | missing | No `Scroll`, `List`, `ScrollAt`, row keys, visible range or scroll state. | Batch 06. Host owns scroll state by key; a list declares only visible rows plus the native prefetch window; row callbacks are synchronous or a host-owned cancellable registration validated by owner and generation. |
| Data views (Tree and Table) | missing | No `Tree`, `Table`, column, row, header, selection or sort surface. | Batches 07 and 08. Generic row/column/item declarations with stable keys and host-owned state handles; no product-specific data model. |
| Custom layout, drawing and parts | missing | No `Control`, `CustomLayout`, `Canvas`, `Draw` or `Hit`; Go painting accessors are not an ABI. | Batch 11. Separate declaration and drawing contexts; drawing/hit callbacks receive laid-out geometry and host state; reject wrong-phase and late calls; do not expose `Box.N`/`GetF`/`GetI`/`GetGen`. |
| Identity, state and lifecycle | partial | Mount key, `MemoOn` version, lifecycle generation/revision, disable/enable, stale-context rejection, child-scope restore, redraw coalescing and counters exist; most state/effect/deferred-action APIs and several error/reentry paths are missing or untested. | Batch 01 hardens the lifecycle and contract tests; 05 adds identity/interaction and deferred actions; 12 adds incremental updates and animation generations. Host owns lifecycle generations and wake coalescing; plugin owns its data; no Go pointer or borrowed `ctx` survives a call. |
| Focus, keyboard, pointer and events | partial | Button click is read through an out parameter and Tab can focus the C button; no key, focus, pointer or handler operations from C. | Batches 05, 09 and 10. Host keeps focus, keyboard, pointer and hit testing; events are read synchronously during declaration or through revocable handlers; stable keys preserve focus across reorder. |
| Styling, theme and responsive | missing | Native Go controls inherit the host theme, but there is no C style, theme-token, scale, state-look or animation surface. | Batches 03, 04 and 12. Semantic theme roles and composite style structs; distinguish default from zero; host scale; state looks and transitions scheduled only while visible. |
| Drag and drop | missing | No drag state, source/target or file-drop operation. | Batch 10. Host owns the platform drag session and hit regions; callbacks are synchronous or revocable; browser `FileRef` never becomes a fabricated path. |
| Resources and media | missing | No icon, image, font, cursor or other owned resource handle in the C ABI. | Batch 04 for icons/images/fonts and release; later for media only if a real need exists. Host-owned handles with generation, quota and release; borrowed bytes are copied. |
| Semantics and accessibility | partial | Native `Column`/`Row`/`Text`/`Button` enter the same semantic tree as Go controls, so basic roles, names and bounds are inherited; no explicit C semantic attributes or custom-control semantics. | Batches 05, 11 and 13. Host builds the semantic tree from native declarations; expose role/label/hint/states/range through arguments; custom draw regions declare roles through host hit options; accessibility requests use the same host path as key/click. |
| Window and platform boundary | host-owned / not applicable | Library loading, validation and unload policy, windows, tray, native menus, dialogs, clipboard, notifications, web views, URL schemes, global shortcuts, autostart, secret store, sleep prevention, elevation and crash handling belong to the host/application; `window` interfaces are host contracts. | Framework provides scope, invalidation and revocation only; applications load and hold the library. No sandbox is promised; disable frees business resources, while the mapping may remain until process exit. |

### Lifecycle, acceptance and platform evidence

| Domain | Lifecycle and acceptance entry points | Platform evidence |
| --- | --- | --- |
| Layout and containers | `capi`: `TestMinimalLoop`, `TestChildFailureRestoresParentScope`; Go: `ui/box_lifetime_test.go` (Box valid until next Begin), `base` layout tests, headless layout snapshots. | Go CI covers Linux/macOS/Windows; pending capi recorded on macOS arm64 with both backends, Windows/Linux amd64 cross-compile only. |
| Text, content and indicators | `capi`: `TestMinimalLoop`; Go: `ui` text/wrap/selection tests, `components` tests, headless screenshots. | Text engines differ by platform (CoreText, DirectWrite, Pango, browser) per [conformance.md](conformance.md); no capi text tests beyond `Text`. |
| Controls and form inputs | `capi`: `TestMinimalLoop` (Button), `TestStableMountAndMemo` (focus survives redraw); Go: `ui` text-entry, choice, select, combobox, slider, tabs and form tests; headless `Session.Type`/`ClickLabel`; manual IME checks in [conformance.md](conformance.md). | Go CI on three platforms; pending capi recorded macOS arm64 only; real IME candidate windows remain manual and unverified on this change. |
| Overlays, menus and popups | Go: `ui` modal/popover/menu/drawer/alert scope and memo tests; headless accessibility tests refuse nodes behind a modal; real-window checks in [conformance.md](conformance.md). | Go CI plus real-window conformance; pending capi none. |
| Scrolling and virtualization | Go: `ui` list/scroll memo and scope tests, `base` list/scroll scope tests; required acceptance is fixed viewport 1k/100k/1M rows with declaration counts only for visible plus prefetch. | Go CI; Linux `Precise` smooth scrolling is a documented gap in [conformance.md](conformance.md); pending capi none. |
| Data views (Tree and Table) | Go: `ui` tree/table memo and table-column tests; required acceptance is a synthetic file tree and data table with stable keys, sort, selection and focus. | Go CI; accessibility table roles and platform differences in [accessibility.md](accessibility.md); pending capi none. |
| Custom layout, drawing and parts | Go: `ui/control_test.go`, `ui/control_memo_test.go`, `ui/control_parts_test.go`, draw tests; required acceptance is a self-drawn editor region with measure, clip, hit and scale, and rejection of wrong-phase/late calls. | Go CI and headless screenshots; pending capi none. |
| Identity, state and lifecycle | `capi`: `TestContextExpires`, `TestStableMountAndMemo`, `TestTwoInstancesIsolated`, `TestDisableEnableGeneration`, `TestChildFailureRestoresParentScope`, `TestBackendMetadata`, `TestHeaderCompilesAsCAndCPlusPlus`; Go: `base/frame_generation_test.go`, `base/memo_retention_test.go`, `base/page_retry_test.go`, `base/reuse_test.go`, `ui` memo/effect/scope tests. | Pending capi recorded macOS arm64 both backends with the same C client; Windows/Linux native runs not recorded; see the lifecycle audit below. |
| Focus, keyboard, pointer and events | `capi`: `TestStableMountAndMemo` (Tab focus, focus kept across redraw), `TestTwoInstancesIsolated`; Go: `ui/page_focus_test.go`, `ui/page_behavior_test.go`, headless key tests. | Go CI; real-window pointer/keyboard and IME checks in [conformance.md](conformance.md); pending capi macOS arm64 only. |
| Styling, theme and responsive | Go: `ui/memo_test.go` theme/scale/font invalidation, `ui` style tests, `tools/visualparity` layout golden within 0.5 px and light/dark/1x/1.5x/2x probes ([conformance.md](conformance.md)). | Visual parity runs per platform; text is explicitly not pixel-identical; pending capi none. |
| Drag and drop | Go: `ui` drag memo/scope tests, `base/drag_scope_test.go`, `base/filedrop_scope_test.go`; host file drag and drop in [system-integrations.md](system-integrations.md). | Go CI; Linux native Wayland and several desktop placements remain documented gaps; pending capi none. |
| Resources and media | Go: image/font tests and visual parity; resource handle invalidation and release tests are to be added with batch 04. | Go CI; pending capi none. |
| Semantics and accessibility | Go/headless: `headless/access_test.go`, `Session.Access`/`AccessByRole`/`AccessByName`/`PerformAccess`; platform verification recorded in [accessibility.md](accessibility.md). | Windows UIA client and Linux AT-SPI client were exercised per [accessibility.md](accessibility.md); macOS VoiceOver not run; Windows arm64 UIA is absent. Pending capi inherits native nodes only. |
| Window and platform boundary | `capi`: host-side test loader (`loader_purego_test.go`, darwin/linux build tag) and `app.NewDriver` headless page; host docs [system-integrations.md](system-integrations.md), [web-deployment.md](web-deployment.md), [conformance.md](conformance.md). | Recorded macOS arm64 capi acceptance; Windows/Linux amd64 cross-compile only; Web target not covered by capi. |

## Roadmap mapping (planning labels)

The matrix feeds the delivery batches in the pending roadmap; it does not
replace their acceptance gates. The mapping is:

| Batch | Domains and focus in this matrix |
| --- | --- |
| 01 Baseline and matrix | This inventory; identity/state/lifecycle hardening; contract, error, reentry, wake and cleanup tests or recorded gaps. |
| 02 Generation and compatibility check | Explicit allowlist, operation numbering, header/layout/size assertions and migration of the initial five operations. |
| 03 Basic layout and theme | Layout/containers, styling/theme/responsive: sizes, alignment, spacing, clipping, semantic colours, scale, defaults vs zero. |
| 04 Content and resources | Text/content/indicators, resources/media, basic containers and button variants. |
| 05 Identity and interaction | Identity/lifecycle, focus/keyboard/pointer/events, semantics: stable keys, focus, hit testing, sync vs revocable callbacks. |
| 06 Scrolling and virtualization | Scrolling/virtualization: `Scroll`, `List`, row keys, visible range and scroll restoration. |
| 07 Tree | Data views: tree expansion, selection, keyboard navigation and incremental changes. |
| 08 Table | Data views: columns, headers, selection, horizontal scroll and cross-column navigation. |
| 09 Forms and input | Controls/form inputs: single-line, multiline, select, combobox, checkbox, validation and clipboard with IME. |
| 10 Overlays and cross-region interaction | Overlays/menus/popups, drag and drop, shortcuts and multi-window focus return. |
| 11 Custom layout and drawing | Custom layout/drawing/parts: `Control`, `CustomLayout`, `Canvas`; separate draw and declaration contexts. |
| 12 Incremental updates and animation | Identity/lifecycle and styling/motion: mount identity, lifecycle generation vs content version, local invalidation and animation scheduling. |
| 13 Acceptance and release review | Cross-platform evidence, budgets, examples and contract docs; every scenario compared with its Go reference. |

## Capability details by domain

The tables below give the correspondence for each capability group. The exact
member lists for every group are in [Appendix A](#appendix-a-public-ui-inventory-by-domain).

### Layout and containers

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Basic containers (`Column`, `Row`, `Stack`, `Flow`, `Grid`, `Container`, `Slot`, `Spacer`, `Divider`, `Splitter`) | partial: `Column`, `Row` only | Each container is a declaration on the borrowed context. `Column`/`Row` already take key, grow, gap and a synchronous children callback. `Stack`/`Grid`/`Flow`/`Container`/`Splitter` need their own size-prefixed argument structs; children close through the same parent-restoring callback. |
| Sizing and distribution (`Fill`, `FillWidth`, `FillHeight`, `Grow`, `Gap`, `Basis`, `Size`, `Width`, `Height`, `*Percent`, `Min*`, `Max*`, `Shrink`, `Fit`, `MinContentWidth`, `Mins`, `Maxs`, `SplitterThickness`) | missing | Composite size/layout attributes in one call, not one call per attribute. Zero and default must be distinguishable. Layout values must be finite and non-negative; invalid values reject the call without disturbing already-declared nodes. |
| Spacing and alignment (`Pad*`, `Margin*`, `Center`, `Justify`, `Items`, `Self`) | missing | Encode enum and insets in the same declaration struct. Values follow the host's logical pixels and scale, matching Go layout at the same window size and scale. |
| Positioning and clipping (`Absolute`, `At`, `Inset`, `Top`, `Right`, `Bottom`, `Left`, `Clip`, `Reveal`, `Sticky`, `ColSpan`, `RowSpan`) | missing | Absolute/grid/sticky attributes travel with the element declaration; popup placement is handled in the overlays domain. `Box` is not passed across the boundary; anchors are keys or rects. |
| Box lifetime | Go only | A Go `Box` is valid only for the current paint and panics after the next Begin ([ui/box_lifetime_test.go](../ui/box_lifetime_test.go)); C must use stable keys, never a retained element handle. |

Acceptance for this domain is the Go layout suite, headless layout checks and
the pending `TestMinimalLoop` / `TestChildFailureRestoresParentScope`; native
platform evidence is limited to what [conformance.md](conformance.md) and
`tools/visualparity` record.

### Text, content and indicators

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Text leaves (`Text`, `Textf`, `Paragraph`, `Wrap`) | partial: `Text` only | Borrowed UTF-8 span is copied by the host during the call. Limits in the pending version are 64 KiB per string and 1 MiB per frame; invalid UTF-8, null/truncated spans and limit overflow return an error. Wrapping and paragraph rules belong to the host text engine and theme. |
| Typography and overflow (`Bold`, `Italic`, `Mono`, `MonoFace`, `Strike`, `FontSize`, `Weight`, `LineHeight`, `LineGap`, `MaxLines`, `Ellipsis`, `EllipsisTooltip`, `EllipsisTooltipOn`, `OverflowTooltip`, `OverflowWrap`, `TextStart`, `TextEnd`, `TextCenter`, `TextDirection`, `Highlight`, `Unselectable`, `Caption`, `Text`) | missing | Style values travel with the text declaration in one call; host shapes and clips the line. `EllipsisTooltip` is an overlay/tooltip interaction in the host. Text selection regions stay host-owned unless batch 11 adds custom drawing. |
| Icons and images (`Icon`, `Image`, `IconTransform`, `BindIconHover`) | missing | Images and icons become host-owned resource handles in batch 04; transform and hover state are attributes on the element, not retained Go values. |
| Indicators (`Badge`, `Bubble`, `Kbd`, `Progress`, `Spinner`, `Status`, `Value`, `Circle`, `Pie`, `Segments`) | missing | Host-painted leaves; `Progress` and `Spinner` animate only while on screen. Their semantic role/range is exposed through the host semantic tree. |

Acceptance: `Text` copy and rejection paths in the pending C tests; Go wrap,
text-selection and component tests; headless screenshots for visual checks.
Platform text shaping is intentionally not pixel-identical across platforms
([conformance.md](conformance.md)).

### Controls and form inputs

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Buttons and actions (`Button`, `ButtonBase`, `ActionButton`, `Actions`, `SplitButton`, `Pagination`; `Clicked`, `DoubleClicked`, `ClickModifiers`, `Icon`, `IconOnly`, `Loading`, `Open`, `MenuHint`, `MenuIcon`, `MenuLabel`, `MenuTriggerWidth`) | partial: `Button` click out only | A button is a native host control with stable key and accessible name; click is reported in an out parameter during the frame that delivers it. Loading/disabled states reject presses; split-button menu is an overlay. |
| Toggles and choices (`Checkbox`, `CheckboxBase`, `Switch`, `SwitchBase`, `Toggle`, `ToggleBase`, `Choice`, `Radio`, `RadioBase`, `RadioGroup`, `Tabs`, `TabBase`, `Accordion`, `Collapsible`, `DisclosureBase`; `Disabled`, `Indeterminate`, `Mixed`, `Required`, `ReadOnly`, `Invalid`, `TabClicked`, `TabIcons`, `TabIconOnly`, `Vertical`, `Line`, `Fit`, `SwitchIcons`, `SwitchRecipe`, `SwitchText`, `SwitchType`) | missing | The plugin owns its value or gives a pointer to a host-owned state slot; host updates it and reports change during declaration. Control states map to semantic states and refuse presses when disabled/read-only. State handles are revoked on disable/destroy. |
| Selection and pickers (`Select`, `SelectBase`, `Combobox`, `ComboKey`, `ColorPicker`, `ColorSwatch`, `Slider`, `SliderBase`, `RangeSlider`, `NewAccordionState`, `NewRangeSliderState`; `Clearable`, `Creatable`, `Created`, `Describe`, `DisabledOptions`, `Empty`, `InitialQuery`, `InitiallyOpen`, `Icons`, `Part`, `Picked`, `Placeholder`, `PlaceholderColor`, `Flush`, `NoColor`, `PanelLabels`, `RoundTrigger`, `ShowAlpha`, `TriggerIcon`, `Marks`, `Range`, `Step`) | missing | Popup lists and panels are overlays; row/option callbacks are synchronous or revocable. `Part` exposes laid-out geometry of a composite control to Go; if C needs geometry it is returned from a host call, not by exposing Go layout nodes. |
| Text inputs and forms (`TextField`, `TextFieldBase`, `TextArea`, `Fields`, `FormField`, `Label`, `MaxLength`, `ShowCount`; `Addons`, `Action`, `ActionClicked`, `ActionID`, `AutoGrow`, `Submitted`, `Placeholder`, `ReadOnly`, `Secure`, `Invalid`, `Required`) | missing | Host owns the native text editor, selection, composition/IME and clipboard. The plugin receives text and submission events through the host path; clipboard remains `window.Clipboard`/`app` host-owned. |
| Control state and events | partial only for `Button` | Events are valid only for the paint that delivers them; deferred work uses a cancellable host registration or a redraw request. A disabled slot must not execute old actions (batch 05). |

Acceptance: pending `TestMinimalLoop` and `TestStableMountAndMemo`; Go
`ui` form, choice, select, combobox, slider, tabs and text-entry tests; headless
typing and clicking; real IME candidate checks remain manual per
[conformance.md](conformance.md).

### Overlays, menus and popups

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Dialogs and drawers (`Dialog`, `AlertDialog`, `Drawer`, `Modal`, `Popover`) | missing | Host owns modal focus trap, scrim, close/dismiss handling and Escape/outside-click. The plugin declares content through synchronous callbacks; dismissal is reported through the host event path. |
| Menus and context menus (`Menu`, `MenuAt`, `ContextMenu`, `ContextMenuAt`, `Toasts`, `Overlay`, `PopupLayer`) | missing | Menu items have stable IDs and callbacks; a callback that changes the page runs outside paint through the host deferred-action path. Toasts and overlays are host layers with their own lifecycle; closing/destroying the slot removes its overlays. |
| Placement and tooltips (`Above`, `AboveBox`, `Below`, `BelowBox`, `Beside`, `BesideBox`, `BesideLeft`, `BesideLeftBox`, `Within`, `MatchAnchorWidth`, `Popup`, `Tooltip`, `TooltipOn`, `Header`, `Footer`, `Body`, `Dismissed`) | missing | Popup placement is computed by the host from an anchor key or rectangle and a size-prefixed placement struct; no Go `Box` crosses the boundary. `Dismissed` is read only in the paint that delivered the dismissal. |

Acceptance: Go modal/popover/menu/drawer/alert scope tests, headless
accessibility refusal for nodes behind a modal, and real-window checks in
[conformance.md](conformance.md). None are in the pending initial capi.

### Scrolling and virtualization

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Scroll containers (`Scroll`, `ScrollAt`, `ScrollState`, `ScrollWith`, `Scrollbars`, `AlwaysScrollbars`, `Bars`, `Sideways`, `Sticky`, `Follow`, `Lazy`, `ScrollbarIDs`, `ScrollbarLabels`, `ScrollbarSize`, `ScrollbarValues`, `MinContentWidth`, `Content`, `LayoutScrollArea`) | missing | Host owns the scroll offset and state under the element's stable key; programmatic scrolling is a host call with a key and offset. Scrollbars and sticky behavior are host-rendered. |
| Virtual lists (`List`, `ListRow`, `ListState`; `ListMaxHeight`, `ListMaxWidth`) | missing | The host requests only visible rows plus its native prefetch window. Row keys are stable; reorder/filter must not rely on row numbers. The row callback's storage duration must be confirmed before exposing it; if it can outlive a call, use a host-owned cancellable registration ID revalidated by owner and generation. Never retain a temporary `user` pointer. |
| Redraw and lifecycle | partial: redraw request | Background threads only call the host redraw service with owner and generation; they never hold `ctx`. Hidden or disabled slots stop producing wakeups; late requests are dropped or refused. |

Acceptance is the fixed-viewport comparison at 1 thousand, 100 thousand and
1 million rows, with declaration counts only tracking visible range and
prefetch, plus click-after-scroll checks. Go coverage includes list/scroll
memo and scope tests; pending capi has no scroll implementation.

### Data views (Tree and Table)

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Tree (`Tree`, `NavigateTree`, `TreeState`, `TreeKeys`) | missing | Generic tree declarations with stable node keys, expansion/selection state and keyboard navigation; no product-specific tree or file data. |
| Table (`Table`, `TableState`, `TableColumn`, `TableSource`, `TableSpec`, `RowClicked`, `HeaderClicked`, `FilterClicked`) | missing | Generic rows/columns with stable row keys, column widths, headers, selection, sorting and horizontal scroll. Host owns table state handles; events report row/column identity during the delivering paint. |

Acceptance: a synthetic file tree and data table covering collapse, reorder,
filter, focus, scroll anchor, resizing, updates and cross-column navigation.
Go coverage includes tree/table memo and table-column tests; pending capi has
neither.

### Custom layout, drawing and parts

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Custom control and layout (`Control`, `CustomLayout`, `Canvas`; `Draw`, `DrawOver`) | missing | Declaration and drawing contexts are separate. The host lays out the element and calls draw with the laid-out rectangle, `gfx.State` and opacity. Wrong-phase calls and late callbacks are rejected. `gfx.Canvas` has 250 exported methods; batch 11 must choose a bounded, explicit drawing subset rather than freezing all of them. |
| Hit regions and parts (`Hit`, `HitExact`, `HitOutset`, `HitWith`, `Part`) | missing | Regions declared during draw route pointer/key events back to the same control with a region target; roles and hit options travel with the region. `Box.Part` is a Go select geometry helper and is not itself an ABI. |
| Go painting bridge (`Box.N`, `Box.GetF`, `Box.GetI`, `Box.GetGen`) | not applicable | These expose Go `Frame`/node internals for styled painting; they must not be exported to C. |

Acceptance: a self-drawn editor region with correct measure, clip, hit and
scale; Go `ui` control, control-memo and control-parts tests; headless
screenshots.

### Identity, state and lifecycle

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Mount identity and memoization (`Memo`, `MemoOn`, `MemoCheck`, `ID`, `WithID`, `Key`, `KeyInt`, `Part`, `Each`) | partial: mount key, `MemoOn`, `Key` via mount; no general `Key`/`Each`/`ID`/`State`/`Derived` | Every slot has a stable mount key and a `MountVersion{Lifecycle, Revision, Active}`. Lifecycle generation and content revision move independently; a slot whose version did not move is not declared again while Go siblings still are. General keyed iteration and identity need batch 05. |
| State and effects (`State`, `Derived`, `Effect`, `NewEffect`, `NewEffectKeyed`) | missing | Host-owned state slots or plugin-owned data with explicit invalidation. Effects run off the UI thread and hand results back through the host invalidator; cancellation is tied to page/slot lifetime. |
| Page and frame context (`NewPage`, `CurrentPage`, `CurrentFrame`, `PageBounds`, `InstallPainters`, `Rect`, `State`, `Valid`) | partial: page mounting only | C never receives a Go `Page`/`Frame`. Page bounds and theme are queried through host calls during declaration. `InstallPainters` is a Go host setup hook, not an ABI operation. |
| Deferred actions and visibility (`After`, `Show`, `Hide`) | missing | Deferred actions run outside paint and repaint; if exposed they must be cancellable and bound to slot generation. Hidden slots do not wake or declare. |
| Disable, enable, close and generation | covered (narrow) | `Disable` drains in-flight calls, calls `stop`/`destroy`, releases the instance pointer and retains the slot; `Enable` opens a fresh instance on the same mount key with a new generation; `Close` also retires the owner token. Library unloading stays with the host. |

The detailed audit of the pending lifecycle tests and gaps is in
[Lifecycle audit of the pending initial capi](#lifecycle-audit-of-the-pending-initial-capi).

### Focus, keyboard, pointer and events

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Focus management (`FocusBind`, `FocusedValue`; `AutoFocus`, `RequestFocus`, `FocusGroup`, `FocusOrder`, `TabStop`) | partial: Tab can focus the C button; no C focus API | Host owns focus order and focus trapping. Stable keys keep focus across redraw/reorder; focus requests are deferred until the host can apply them. |
| Keyboard (`Shortcut`, `OnKey`, `NavigationKeys`, `OnPaste`) | missing | Host delivers keys through the same path as Go; handlers return whether the event was consumed. Paste and IME use host text-input events; a terminal-like control gets raw keys as Go does. |
| Pointer and event reads (`Clicked`, `DoubleClicked`, `ClickModifiers`, `Changed`, `Chosen`, `ChosenIndex`) | partial: `Clicked` out parameter | Reads are valid only during the paint that delivers the event. No deferred action runs after the slot is disabled. |
| Keymap and input types (`keymap.Table`, `keymap.Chord`, `gfx.KeyEvent`, `gfx.PointerEvent`, `gfx.ScrollEvent`, `gfx.PinchEvent`, `gfx.FileDropEvent`, `window.TextEvent`) | host-owned types | Input normalization stays in the host and Go layers; C receives small plain-data structs or callback arguments, not Go interfaces or pointers. |

Acceptance: pending `TestStableMountAndMemo` (focus survives redraw) and
`TestTwoInstancesIsolated`; Go page focus/behavior tests and headless key tests;
real IME candidate windows remain manual per [conformance.md](conformance.md).

### Styling, theme and responsive

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Theme and colour (`LightTheme`, `DarkTheme`, `PageTheme`, `RGB`, `RGBA`; `Background`, `Border`, `Color`, `Muted`, `Primary`, `Secondary`, `Success`, `Warning`, `Danger`, `DangerOutline`, `Info`, `Outline`, `Ghost`, `Link`, `Dashed`, `NoColor`, `Stroke`, `Radius`, `Shadow`, `Ring`, `Opacity`, `Gradient`, `GradientStops`) | missing | Prefer semantic theme roles/tokens over raw colours so the host applies light/dark theme and scale. Distinguish "unset" from zero. Composite style values travel in one size-prefixed struct. |
| State looks and motion (`Hover`, `Pressed`, `Focus`, `Focused`, `States`, `StateFrom`, `StateWithin`, `Transition`, `TransitionWith`, `Glide`, `Pose`, `Presence`) | missing | Host tracks hover/pressed/focus state under stable identity and runs transitions only while the element is visible. Hidden/disabled slots produce no continuous wakeups. |
| Responsive and scale (`SizeClass`, `Width`, `AtLeast`, `From`; `Large`, `Small`, `XSmall`, `Variant`, `ButtonRecipe`, `SwitchRecipe`) | missing | Breakpoint queries are host calls evaluated during declaration; window resize invalidates the slot. Scale and font generation changes invalidate memoized content as Go does ([ui/memo_test.go](../ui/memo_test.go)). |

Acceptance: nested layouts, theme switches and scale changes must match the Go
version; `tools/visualparity` layout golden is within 0.5 px and probes light/dark
at 1x/1.5x/2x ([conformance.md](conformance.md)). Text is not required to be
pixel-identical.

### Drag and drop

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Drag state and regions (`Drag`, `DragState`; `DragSource`, `DropTarget`) | missing | Host owns the platform drag session, hit regions and drag preview. Source/target registrations are bound to stable IDs and generation; late callbacks after disable/destroy are refused. |
| File drops (`FilePath`, `DropFiles`, `FileDropState`, `gfx.FileDropEvent`) | missing | Host delivers paths on native targets and `FileRef`-style contents on the browser; `FilePath` returns empty where no path exists rather than fabricating one ([web-deployment.md](web-deployment.md), [system-integrations.md](system-integrations.md)). |

Acceptance: Go drag/scope and file-drop scope tests; real-window checks and
documented platform limits in [system-integrations.md](system-integrations.md).

### Resources and media

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Icons, images and fonts (`gfx.Icon`, `gfx.Bitmap`, `gfx.Image`, `gfx.Surface`, `gfx.CursorImage`, `gfx.FontFace`, `gfx.FontRegistrar`; `ui.Image`, `ui.Icon`; `app.RegisterFont`, `app.FontFamilies`, `app.FileIcon`, `app.SetCursorImage`) | missing | Resources use host-owned handles with owner, generation, quota and explicit release; borrowed byte spans are copied before return. Invalid or released handles fail without partial mutation. Image/font loading may complete asynchronously; callbacks are revalidated and dropped after destroy. |
| Media and platform-owned assets (audio, video, window icon, cursor, web views) | host-owned | Audio/video and platform assets stay in `app`/`audio`/`video`/`window` and are not part of the first ABI batches. `gfx.Canvas` drawing primitives are handled under custom drawing, not as resources. |

Acceptance for batch 04 must add invalidation, quota and release tests on top of
the existing Go image/font tests. Pending capi has no resource handle.

### Semantics and accessibility

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Semantic attributes (`Hint`, `Label`, `LabelFor`, `Live`; `gfx.Role`, `gfx.HitOptions`, `gfx.LiveRegion`) | partial: native roles/names from `Column`/`Row`/`Text`/`Button` | Expose accessible name, description/hint, role, live setting and states through declaration arguments. `LabelFor` associates a label with a control ID. The host builds the same flat node list in paint order described in [accessibility.md](accessibility.md). |
| Accessibility requests (`app.AccessRequest`, `app.AccessAction`, `Driver.Accessibility`, `Driver.PerformAccess`, `headless.Session.Access`, `PerformAccess`, `LocateNode`) | host-owned | Requests are carried out through the same focus/click/key/text path as a person's input; modal, disabled, read-only and role refusals stay host-enforced. Custom regions declare roles and hit options in draw; stale node IDs are refused. |

Acceptance: `headless/access_test.go`, `Session.Access*`/`PerformAccess`, and
the platform verification table in [accessibility.md](accessibility.md)
(Windows UIA client and Linux AT-SPI exercised; macOS VoiceOver not run;
Windows arm64 UIA missing; flat tree on Windows/macOS). Pending capi adds no
semantic attribute of its own.

### Window and platform boundary

| Capability group | Initial capi | Correspondence and lifecycle |
| --- | --- | --- |
| Host/application responsibilities (`app` 109 functions/100 types/252 methods, 44 `Capability` constants; `window` 11 types; `window.Invalidator`, `window.Clipboard`, `window.TextInput`, `window.Appearance`) | host-owned | The application validates and loads the shared library, resolves `viva_plugin_open`, owns the mapping and decides when (or whether) to unload; `capi.Mount` takes an already-resolved symbol and never calls `dlopen`. Framework provides mount, scope, invalidation and revocation. |
| Window and integration surface (`SetClipboardText`, `TitlebarInsets`, `WithoutEditMenu`, `MovesWindow`, `NativeView`; `app.Window`, `app.Application`, `app.ContentWindow`, `app.StatusItem`, `app.WebView`, dialogs, notifications, URL schemes, global shortcuts, autostart, secret store, sleep prevention, elevation, crash handling) | host-owned / not applicable | These stay in Go and are not frozen into the C ABI. Optional capability bits are published only after their lifecycle tests exist. The C ABI is in-process trusted code and promises no sandbox. |
| Host-owned library policy | host-owned | The pending initial version deliberately leaves library source verification, loading and physical unloading to the host; disable frees plugin business resources while the mapping may remain until process exit. |

Acceptance: `capi` tests mount a host-side test loader (`loader_purego_test.go`,
build tag `darwin || linux`) inside `app.NewDriver` and `ui/desktop`; host
contracts are documented in [system-integrations.md](system-integrations.md),
[web-deployment.md](web-deployment.md), [conformance.md](conformance.md) and
the `window-*.md` documents.

## Lifecycle audit of the pending initial capi

This is a static audit of the pending `capi` files and tests; this document
does not run them. It records what the initial version has and the gaps that
batch 01 must close or keep marked.

| Check required by the roadmap | Pending initial state | Evidence or gap |
| --- | --- | --- |
| Old binary/header contract | Partial | `viva.h` carries ABI major/minor/build constants and size/offset assertions; `TestHeaderCompilesAsCAndCPlusPlus` compiles the header; `TestBackendMetadata` pins `ABISizes` to `{32, 48, 16, 24}`; `validatePluginHeader` checks major/minor/build/size/features/callbacks. **Gap:** no test found that rejects an incompatible header, a short struct, a null callback or an unsupported feature bit. |
| Repeated disable/enable | Partial | `TestDisableEnableGeneration` disables, checks `StateRetained` and zero instance pointer, rejects old-generation redraw, enables with a new generation and checks fresh state. **Gap:** no repeated-cycle loop, no drain-timeout test, no in-flight callback-drain test. |
| Error recovery | Partial | `TestChildFailureRestoresParentScope` checks a failing children callback still restores the parent scope, disables the slot, records `LastError`, keeps Go siblings working and leaks no scopes/leases. **Gap:** no test found for draw failure, panic guard, `VIVA_ERR_WRONG_THREAD`, invalid/truncated/null arguments, invalid UTF-8 or limit overflow. |
| Re-entrancy | Not tested | Scopes and thread checks exist, but no test found for a plugin re-entering top-level draw, switching pages or disabling itself inside a callback. |
| Background wake | Partial | `request_redraw(owner, generation)` is callable with `ctx == 0`; accepted requests coalesce into one revision bump per pending batch and call `Wake` once. `TestStableMountAndMemo` verifies coalescing from a test call. **Gap:** no concurrent background-thread wake/invalidator test in the framework acceptance. |
| Stale requests | Partial | `TestContextExpires` rejects a replayed previous-draw context with `STALE_CTX`; `TestDisableEnableGeneration` rejects old-generation redraw before and after re-enable. **Gap:** stale requests after `Close`/owner retirement and stale child callbacks after disable are not separately tested. |
| Resource/instance/lease cleanup | Partial | Minimal, child-failure and disable tests assert `ActiveInstances`, `ActiveScopes` and `Leases` return to zero. **Gap:** no repeated lifecycle loop or listener/overlay leak check. |
| Callback lifetime | Partial | Children callbacks are synchronous and parent scope is restored even on failure; `ctx` is retired when draw returns. **Gap:** limits (`maxTextBytes` 64 KiB, `maxFrameTextBytes` 1 MiB, `maxElementsPerFrame` 4096, `maxDepth` 32, `maxArgsSize` 4096) and nested-depth rejection are not covered by a found test. |
| Same client for both backends | Covered as harness, recorded on macOS only | `capi/test.sh` builds the C client once, runs purego and cgo against it and checks the SHA-256 is unchanged; `TestMain` also checks SHA-256 before/after. The pending roadmap records macOS arm64 acceptance of both backends; Windows/Linux native runs are not recorded. |
| Platform test entry | Gap outside macOS | `capi/client_test.go` returns early on non-darwin/linux and `buildClient` rejects other systems; `loader_purego_test.go` is build-tagged `darwin || linux`; `capi/test.sh` uses `sh`/`cc`. Windows/Linux amd64 evidence is default-package cross-compilation only. |

Lifecycle state sequence implemented by the pending version: `loaded`,
`active`, `draining`, `stopped`, `destroyed`, `retained`. `Disable` sets the
slot inactive, waits up to 2 seconds for in-flight leases, calls `stop` then
`destroy`, clears the instance pointer and retains the slot; `Enable` increments
the lifecycle generation and calls `open` again; `Close` also removes the owner
token from the redraw registry. `MountVersion` separates lifecycle generation
from redraw revision, and the pending `View` wraps the slot in `ui.MemoOn`.

## Platform evidence and gaps

### Framework on `main`

- `.github/workflows/ci.yml` runs formatting, vet and tests on Linux, macOS and
  Windows, plus the web/WASM build and browser checks. This change is
  documentation-only and did not run the Go gate; another worktree owns that
  run.
- [conformance.md](conformance.md) records the real-window scenarios,
  `cmd/viva-conformance`, `tools/conformance/run.sh`, and the documented
  platform gaps (native Wayland, Linux `Precise` scrolling, Windows TSF,
  Windows toast notifications, notification click callbacks, fullscreen on
  Windows/Linux, native application menu outside macOS, HDR/colour management,
  Windows arm64 UI Automation, AppImage, flat accessibility tree on
  Windows/macOS, XIM, `Canvas.LabelQuad` on some targets, and more).
- [accessibility.md](accessibility.md) records platform verification: Windows
  UIA client and Linux AT-SPI client were exercised; macOS VoiceOver was not
  run and Windows arm64 UIA is absent.
- [conformance.md](conformance.md) also records `tools/visualparity`: layout
  golden within 0.5 px, light/dark at 1x/1.5x/2x, while text is explicitly not
  pixel-identical across platforms.
- [system-integrations.md](system-integrations.md) and
  [web-deployment.md](web-deployment.md) hold the per-platform capability
  differences; the browser reports only the capabilities listed there and
  returns `ErrUnsupported`/`ErrAsyncRequired` for the rest.

### Pending initial capi

- Recorded in the pending roadmap: macOS arm64 acceptance with both `purego`
  and `capi_cgo` using the same C client; Windows and Linux amd64 only
  cross-compile the default package. This document did not re-run those checks.
- The test code targets `darwin` and `linux` only; there is no Windows native
  test entry and no Linux acceptance record. No Web target is in scope.
- Performance, scrolling and background-thread data from the independent
  experiment are not framework acceptance evidence, per the pending roadmap.
- Real-window behaviour (IME, drag and drop, overlays, accessibility clients)
  still needs the target-platform checks listed in [conformance.md](conformance.md)
  and [accessibility.md](accessibility.md) before any batch claims it.

## Not covered by this pass

- The 64 `ui` subpackages (103 funcs, 190 types, 471 methods) and the
  `components` recipes (102 files, 221 funcs, 410 types, 585 methods) are
  counted but not mapped item by item. They compose `ui`/`base`/`gfx`; any
  later ABI work should satisfy them with generic primitives and resources, not
  with per-component or per-product operations.
- `base` exported methods on types other than `Box` (1,220 methods, including
  `Frame` 131, `Page` 126, `MenuItems` 48, `Extra` 40 and state types) are not
  individually mapped; they are implementation surfaces. `base`-only helpers
  such as `ViewOf`, `WidgetsOf`, `SetControlPainter`, `InstallPainters` are
  referenced where relevant but not frozen.
- `gfx.Canvas`'s 250 methods are counted as one surface and not individually
  classified; batch 11 must select an explicit bounded drawing subset.
- `app.Driver`'s 93 methods are the test/headless driver surface, not an
  application C ABI. Platform integration APIs in `app` (clipboard, dialogs,
  notifications, status item, web view, schemes, shortcuts, secret store,
  autostart, sleep prevention, elevation, crash handling) are host-owned.
- `audio`, `video`, `update`, `markdown`, `document`, `field`, `style`, `text`,
  `headless`, `inspector`, `leaks`, `diagnostics`, `tools`, `website` and
  `examples` were not itemized. They are outside the UI ABI inventory unless a
  future batch needs them.
- No performance, binary-size, memory or scroll measurements are claimed here;
  no physical unload/dlclose policy is decided; no sandbox is promised; no
  cross-version compatibility is promised before 1.0.
- No framework code, header generation, ABI table or generator was added by
  this document.

## Appendix A: public `ui` inventory by domain

Names are the exported functions/methods counted in the headline numbers. The
`ui` functions are package-level functions; the `Box` methods are methods on
`base.Box` exposed through `ui.Box`. Counts are repeated for verification.

### Layout and containers (10 `ui` funcs, 55 `Box` methods)

- `ui`: Column, Container, Divider, Flow, Grid, Row, Slot, Spacer, Splitter, Stack
- `Box`: Absolute, At, Basis, Bottom, Center, Children, Clip, ColSpan, Column, Fill, FillHeight, FillWidth, Gap, Grow, Height, HeightPercent, Inset, Items, Justify, Left, Margin, MarginBottom, MarginLeft, MarginRight, MarginSides, MarginTop, MarginX, MarginY, MaxHeight, MaxHeightPercent, MaxWidth, MaxWidthPercent, Maxs, MinHeight, MinWidth, Mins, Pad, PadBottom, PadLeft, PadRight, PadSides, PadTop, PadX, PadY, Reveal, Right, Row, RowSpan, Self, Shrink, Size, SplitterThickness, Top, Width, WidthPercent

### Text, content and indicators (12 `ui` funcs, 29 `Box` methods)

- `ui`: Badge, Bubble, Icon, Image, Kbd, Paragraph, Progress, Spinner, Text, Textf, TextSelectionArea, Wrap
- `Box`: Bold, Caption, Circle, Ellipsis, EllipsisTooltip, EllipsisTooltipOn, FontSize, Highlight, IconTransform, Italic, LineGap, LineHeight, MaxLines, Mono, MonoFace, OverflowTooltip, OverflowWrap, Pie, Segments, Status, Strike, Text, TextCenter, TextDirection, TextEnd, TextStart, Unselectable, Value, Weight

### Controls and form inputs (41 `ui` funcs, 53 `Box` methods)

- `ui`: Accordion, ActionButton, Actions, Button, ButtonBase, Checkbox, CheckboxBase, Choice, Collapsible, ColorPicker, ColorSwatch, ComboKey, Combobox, DisclosureBase, Fields, FormField, Label, MaxLength, NewAccordionState, NewRangeSliderState, Pagination, Radio, RadioBase, RadioGroup, RangeSlider, Select, SelectBase, SelectGroups, ShowCount, Slider, SliderBase, SplitButton, Switch, SwitchBase, TabBase, Tabs, TextArea, TextField, TextFieldBase, Toggle, ToggleBase
- `Box`: Action, ActionClicked, ActionID, Addons, AutoGrow, Clearable, ComboState, Creatable, Created, Describe, Disabled, DisabledOptions, Empty, Fit, Flush, Icon, IconOnly, Icons, Indeterminate, InitialQuery, InitiallyOpen, Invalid, Line, Loading, Marks, MenuHint, MenuIcon, MenuLabel, MenuTriggerWidth, Mixed, Open, PanelLabels, Part, Picked, Placeholder, PlaceholderColor, Range, ReadOnly, Required, RoundTrigger, Secure, ShowAlpha, Step, Submitted, SwitchIcons, SwitchRecipe, SwitchText, SwitchType, TabClicked, TabIconOnly, TabIcons, TriggerIcon, Vertical

### Overlays, menus and popups (12 `ui` funcs, 17 `Box` methods)

- `ui`: AlertDialog, ContextMenu, ContextMenuAt, Dialog, Drawer, Menu, MenuAt, Modal, Overlay, Popover, PopupLayer, Toasts
- `Box`: Above, AboveBox, Below, BelowBox, Beside, BesideBox, BesideLeft, BesideLeftBox, Body, Dismissed, Footer, Header, MatchAnchorWidth, Popup, Tooltip, TooltipOn, Within

### Scrolling and virtualization (4 `ui` funcs, 17 `Box` methods)

- `ui`: LayoutScrollArea, List, Scroll, ScrollAt
- `Box`: AlwaysScrollbars, Bars, Content, Follow, Lazy, ListMaxHeight, ListMaxWidth, MinContentWidth, ScrollState, ScrollWith, ScrollbarIDs, ScrollbarLabels, ScrollbarSize, ScrollbarValues, Scrollbars, Sideways, Sticky

### Data views (Tree and Table) (3 `ui` funcs, 4 `Box` methods)

- `ui`: NavigateTree, Table, Tree
- `Box`: FilterClicked, HeaderClicked, RowClicked, TreeKeys

### Custom layout, drawing and parts (3 `ui` funcs, 10 `Box` methods)

- `ui`: Canvas, Control, CustomLayout
- `Box`: Draw, DrawOver, GetF, GetGen, GetI, Hit, HitExact, HitOutset, HitWith, N

### Identity, state and lifecycle (20 `ui` funcs, 5 `Box` methods)

- `ui`: After, CurrentFrame, CurrentPage, Derived, Each, Effect, ID, InstallPainters, Key, KeyInt, Memo, MemoCheck, MemoOn, NewEffect, NewEffectKeyed, NewPage, PageBounds, Part, State, WithID
- `Box`: Hide, Rect, Show, State, Valid

### Focus, keyboard, pointer and events (3 `ui` funcs, 15 `Box` methods)

- `ui`: FocusBind, FocusedValue, Shortcut
- `Box`: AutoFocus, Changed, Chosen, ChosenIndex, ClickModifiers, Clicked, DoubleClicked, FocusGroup, FocusOrder, NavigationKeys, OnKey, OnPaste, RequestFocus, Shortcut, TabStop

### Styling, theme and responsive (8 `ui` funcs, 41 `Box` methods)

- `ui`: AtLeast, DarkTheme, LightTheme, PageTheme, RGB, RGBA, SizeClass, Width
- `Box`: Background, Border, ButtonRecipe, Color, Danger, DangerOutline, Dashed, Focus, Focused, From, Ghost, Glide, Gradient, GradientStops, Hover, Info, Large, Link, Muted, NoColor, Opacity, Outline, Pose, Presence, Pressed, Primary, Radius, Ring, Secondary, Shadow, Small, StateFrom, States, StateWithin, Stroke, Success, Transition, TransitionWith, Variant, Warning, XSmall

### Drag and drop (2 `ui` funcs, 3 `Box` methods)

- `ui`: Drag, FilePath
- `Box`: DragSource, DropFiles, DropTarget

### Resources and media (1 `ui` func, 1 `Box` method)

- `ui`: BindIconHover
- `Box`: BindIconHover

### Semantics and accessibility (0 `ui` funcs, 4 `Box` methods)

- `ui`: (none)
- `Box`: Hint, Label, LabelFor, Live

### Window and platform boundary (3 `ui` funcs, 2 `Box` methods)

- `ui`: SetClipboardText, TitlebarInsets, WithoutEditMenu
- `Box`: MovesWindow, NativeView
