//go:build darwin || linux || windows

package capi

import (
	"fmt"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

// scope is one borrowed draw context handed to a plugin. A plugin holds it as
// an opaque VivaCtx; the host keeps the state. The scope lives for exactly one
// plugin draw call: it is registered before the call and retired when the call
// returns, so a context kept past the call is rejected as stale.
type scope struct {
	id        uint32
	gen       uint32
	ctx       uint64
	inst      *Instance
	page      *ui.Page
	thread    int64  // app.ThreadID of the thread that owns the draw
	lifecycle uint64 // the slot's lifecycle generation when the draw started
	draw      uint64 // this slot's draw epoch, used to prune stale records

	active atomic.Bool

	// UI thread only, while active.
	depth        int
	textBytes    int
	iconCommands int
	elements     int

	// pendingLayout is the grouped layout a plugin submitted for the next
	// element declared in this scope. It is consumed by that declaration and
	// must never leak out of a children callback.
	pendingLayout    layoutValues
	hasPendingLayout bool
	pendingStyle     styleValues
	hasPendingStyle  bool

	// pendingKey is the explicit stable string key set by VIVA_OP_KEY for the
	// next element declared in this scope. pendingFocus is the focus request
	// and callback set by VIVA_OP_FOCUS for that same element.
	pendingKey     string
	hasPendingKey  bool
	pendingFocus   focusValues
	hasFocus       bool
	pendingDraw    drawValues
	hasPendingDraw bool
	pendingTip     tooltipValues
	hasTip         bool

	// path names the containers enclosing the current declaration, so a form
	// control's host-owned state follows its place in the tree rather than a
	// raw numeric key that may repeat in sibling scopes.
	path []string

	// borrows owns the pinned read-only snapshots returned to C during this
	// outer draw callback. They stay valid across later VivaCall calls and
	// children callbacks until draw returns, then are released together.
	borrows borrowArena

	// anchors remembers the Box of every keyed element declared at each
	// depth in this draw, so a Menu, ContextMenu or Popover can attach to an
	// element declared earlier in the same scope.
	anchors map[anchorKey]ui.Box

	// menu is the MenuItems currently being declared by VIVA_OP_MENU_ROW.
	menu *ui.MenuItems
}

type anchorKey struct {
	depth int
	key   uint32
}

type tooltipValues struct {
	text    string
	side    ui.TooltipSide
	setSide bool
}

var scopes struct {
	mu   sync.RWMutex
	byID map[uint32]*scope
}

// contextSeq hands out one identity sequence for every kind of borrowed
// context (declaration scope, paint scope, layout scope). The low half is the
// slot and the high half the generation, so a context number is unique across
// all registries and a reused slot never matches an old context.
var contextSeq atomic.Uint64

func nextContextID() (id, gen uint32, ctx uint64) {
	n := contextSeq.Add(1)
	return uint32(n), uint32(n >> 32), n
}

// registerScope publishes s and returns the opaque context value the plugin
// receives.
func registerScope(s *scope) uint64 {
	s.id, s.gen, s.ctx = nextContextID()
	s.active.Store(true)
	scopes.mu.Lock()
	if scopes.byID == nil {
		scopes.byID = make(map[uint32]*scope, 4)
	}
	scopes.byID[s.id] = s
	scopes.mu.Unlock()
	stats.activeScopes.Add(1)
	return s.ctx
}

func unregisterScope(s *scope) {
	if s == nil {
		return
	}
	if s.active.Swap(false) {
		stats.activeScopes.Add(-1)
	}
	scopes.mu.Lock()
	delete(scopes.byID, s.id)
	scopes.mu.Unlock()
}

func lookupScope(ctx uint64) (*scope, int32) {
	id := uint32(ctx)
	gen := uint32(ctx >> 32)
	scopes.mu.RLock()
	s := scopes.byID[id]
	scopes.mu.RUnlock()
	if s != nil && s.gen == gen && s.active.Load() {
		return s, statusOK
	}
	if activeOtherContext(ctx) {
		stats.rejectedWrongPhase.Add(1)
		return nil, statusWrongPhase
	}
	return nil, statusStaleCtx
}

// activeOtherContext reports whether ctx names a live paint or layout context,
// so a declaration call made during the paint or layout phase reads as the
// wrong phase rather than a stale context.
func activeOtherContext(ctx uint64) bool {
	return paintContextLive(ctx) || layoutContextLive(ctx)
}

// scopeContextLive reports whether ctx names a live declaration scope, without
// the wrong-phase translation lookupScope applies.
func scopeContextLive(ctx uint64) bool {
	id, gen := uint32(ctx), uint32(ctx>>32)
	scopes.mu.RLock()
	s := scopes.byID[id]
	scopes.mu.RUnlock()
	return s != nil && s.gen == gen && s.active.Load()
}

// check answers whether a call may declare UI right now: the context must be
// live, the call must come from the thread that owns the draw, the page must
// still be the page that mounted the slot, and the slot must still be active
// at the same lifecycle generation.
func (s *scope) check(callerThread int64) int32 {
	if !s.active.Load() {
		stats.rejectedStale.Add(1)
		return statusStaleCtx
	}
	if s.thread != 0 && callerThread != s.thread {
		stats.rejectedWrongThread.Add(1)
		return statusWrongThread
	}
	page, ok := currentPage()
	if !ok || page != s.page {
		stats.rejectedStale.Add(1)
		return statusStaleCtx
	}
	if !s.inst.isActive() || s.inst.lifecycleGen.Load() != s.lifecycle {
		stats.rejectedInactive.Add(1)
		stats.callsAfterStop.Add(1)
		return statusNotActive
	}
	return statusOK
}

// currentPage is the page being declared. It panics outside a declaration, so
// a call from a plugin's own thread reads as "not this page" rather than
// crashing the host.
func currentPage() (page *ui.Page, ok bool) {
	defer func() {
		if recover() != nil {
			page, ok = nil, false
		}
	}()
	return ui.CurrentPage(), true
}

// guard turns a panic inside host code into a status, so a plugin never sees a
// Go panic unwind through its frame.
func guard(status *int32, where string) {
	if r := recover(); r != nil {
		stats.panics.Add(1)
		noteError(fmt.Errorf("capi: panic in %s: %v", where, r))
		*status = statusCallback
	}
}

func (s *scope) takeLayout() (layoutValues, bool) {
	if !s.hasPendingLayout {
		return layoutValues{}, false
	}
	l := s.pendingLayout
	s.pendingLayout = layoutValues{}
	s.hasPendingLayout = false
	return l, true
}

func (s *scope) rejectPendingLayout() bool {
	if !s.hasPendingLayout {
		return false
	}
	s.pendingLayout = layoutValues{}
	s.hasPendingLayout = false
	stats.rejectedInvalid.Add(1)
	return true
}

func (s *scope) takeStyle() (styleValues, bool) {
	if !s.hasPendingStyle {
		return styleValues{}, false
	}
	st := s.pendingStyle
	s.pendingStyle = styleValues{}
	s.hasPendingStyle = false
	return st, true
}

func (s *scope) rejectPendingStyle() bool {
	if !s.hasPendingStyle {
		return false
	}
	s.pendingStyle = styleValues{}
	s.hasPendingStyle = false
	stats.rejectedInvalid.Add(1)
	return true
}

// dropKey consumes a pending VIVA_OP_KEY for an element that has no identity
// in Viva (text, icons, images and leaves), so it cannot leak to a sibling.
func (s *scope) dropKey() {
	s.pendingKey = ""
	s.hasPendingKey = false
}

// declareKeyless prepares an element that has no identity in Viva: a pending
// string key is consumed and ignored, while a pending focus configuration or
// tooltip has nothing to apply to and is rejected.
func (s *scope) declareKeyless() int32 {
	s.dropKey()
	if _, hasFocus := s.takeFocus(); hasFocus {
		stats.rejectedInvalid.Add(1)
		return statusInvalidArg
	}
	if _, hasTip := s.takeTooltip(); hasTip {
		stats.rejectedInvalid.Add(1)
		return statusInvalidArg
	}
	return statusOK
}

func (s *scope) rejectPendingKey() bool {
	if !s.hasPendingKey {
		return false
	}
	s.pendingKey = ""
	s.hasPendingKey = false
	stats.rejectedInvalid.Add(1)
	return true
}

func (s *scope) takeDraw() (drawValues, bool) {
	if !s.hasPendingDraw {
		return drawValues{}, false
	}
	d := s.pendingDraw
	s.pendingDraw = drawValues{}
	s.hasPendingDraw = false
	return d, true
}

func (s *scope) rejectPendingDraw() bool {
	if !s.hasPendingDraw {
		return false
	}
	s.pendingDraw = drawValues{}
	s.hasPendingDraw = false
	stats.rejectedInvalid.Add(1)
	return true
}

func (s *scope) takeFocus() (focusValues, bool) {
	if !s.hasFocus {
		return focusValues{}, false
	}
	f := s.pendingFocus
	s.pendingFocus = focusValues{}
	s.hasFocus = false
	return f, true
}

func (s *scope) rejectPendingFocus() bool {
	if !s.hasFocus {
		return false
	}
	s.pendingFocus = focusValues{}
	s.hasFocus = false
	stats.rejectedInvalid.Add(1)
	return true
}

func (s *scope) takeTooltip() (tooltipValues, bool) {
	if !s.hasTip {
		return tooltipValues{}, false
	}
	t := s.pendingTip
	s.pendingTip = tooltipValues{}
	s.hasTip = false
	return t, true
}

func (s *scope) rejectPendingTooltip() bool {
	if !s.hasTip {
		return false
	}
	s.pendingTip = tooltipValues{}
	s.hasTip = false
	stats.rejectedInvalid.Add(1)
	return true
}

// applyTooltip attaches a consumed tooltip to an element that has a Hit
// identity. An element without an identity cannot show a tooltip.
func (s *scope) applyTooltip(box ui.Box, t tooltipValues, has bool) (ui.Box, int32) {
	if !has {
		return box, statusOK
	}
	if box.N().ID.IsZero() {
		stats.rejectedInvalid.Add(1)
		return box, statusInvalidArg
	}
	box = box.Tooltip(t.text)
	if t.setSide {
		box = box.TooltipOn(t.side)
	}
	return box, statusOK
}

// recordAnchor remembers the Box of a keyed element at the current depth.
func (s *scope) recordAnchor(key uint32, box ui.Box) {
	if s.anchors == nil {
		s.anchors = make(map[anchorKey]ui.Box, 8)
	}
	s.anchors[anchorKey{depth: s.depth, key: key}] = box
}

func (s *scope) anchor(key uint32) (ui.Box, bool) {
	if s.anchors == nil {
		return ui.Box{}, false
	}
	box, ok := s.anchors[anchorKey{depth: s.depth, key: key}]
	return box, ok
}

func (s *scope) beginElement() int32 {
	if s.menu != nil {
		stats.rejectedInvalid.Add(1)
		return statusInvalidArg
	}
	s.elements++
	if s.elements > maxElementsPerFrame {
		stats.rejectedLimit.Add(1)
		return statusLimit
	}
	return statusOK
}

// setKey names the next declared element. A top-level element is named under
// the slot's stable mount key, so two instances of the same plugin never share
// a key and a slot keeps its identity across paints. A nested element is named
// among its parent's children, where the key is already unique, so the numeric
// key goes straight to ui.KeyInt without building a string per declaration.
func (s *scope) setKey(key uint32) {
	if s.hasPendingKey {
		name := s.pendingKey
		s.dropKey()
		if s.depth == 0 {
			name = s.inst.mountKey + ":" + name
		}
		ui.Key(name)
		return
	}
	if s.depth == 0 {
		ui.Key(s.inst.mountKey + ":" + strconv.FormatUint(uint64(key), 10))
		return
	}
	ui.KeyInt(int(key))
}

// elementKeyLabel is the key of the next element as a path component: the
// pending VIVA_OP_KEY string when one is set, otherwise the numeric key. It
// must be read before setKey consumes the pending key.
func (s *scope) elementKeyLabel(key uint32) string {
	if s.hasPendingKey {
		return "k:" + s.pendingKey
	}
	return "n:" + strconv.FormatUint(uint64(key), 10)
}

// formKey names one form control's host-owned state within the slot: the
// enclosing container keys plus the control's own key.
func (s *scope) formKey(key uint32) string {
	if len(s.path) == 0 {
		return s.elementKeyLabel(key)
	}
	out := ""
	for _, part := range s.path {
		out += part + "/"
	}
	return out + s.elementKeyLabel(key)
}

// setIdentityKey names the next declared element under a string unique to the
// slot: used for the options of a RadioGroup, which are not capi controls.
func (s *scope) setIdentityKey(name string) {
	s.dropKey()
	ui.Key(s.inst.mountKey + ":" + name)
}

func (s *scope) pushPath(part string) { s.path = append(s.path, part) }

func (s *scope) popPath() {
	if len(s.path) > 0 {
		s.path = s.path[:len(s.path)-1]
	}
}

// callChildren runs a plugin's children callback inside the container being
// declared. It never lets a failure escape: the container's Children callback
// returns normally, so the host's parent scope is restored whatever the plugin
// did.
func (s *scope) callChildren(children, user uintptr) (childStatus int32) {
	if children == 0 {
		return statusOK
	}
	if s.depth >= maxDepth {
		stats.rejectedLimit.Add(1)
		return statusLimit
	}
	if !s.inst.enter() {
		stats.rejectedInactive.Add(1)
		stats.callsAfterStop.Add(1)
		return statusNotActive
	}
	s.depth++
	if d := int64(s.depth); d > stats.maxDepth.Load() {
		stats.maxDepth.Store(d)
	}
	stats.childCallbacks.Add(1)
	func() {
		defer guard(&childStatus, "children")
		childStatus = callTwo(children, s.ctx, uint64(user))
	}()
	dangling := s.rejectPendingLayout()
	if s.rejectPendingStyle() {
		dangling = true
	}
	if s.rejectPendingKey() {
		dangling = true
	}
	if s.rejectPendingFocus() {
		dangling = true
	}
	if s.rejectPendingTooltip() {
		dangling = true
	}
	if s.rejectPendingDraw() {
		dangling = true
	}
	if dangling && childStatus == statusOK {
		childStatus = statusInvalidArg
	}
	s.depth--
	s.inst.leave()
	return childStatus
}

// callMenuBody runs a menu rows callback with the menu being declared active.
// Unlike a container children callback, element declarations are refused while
// it runs; only VIVA_OP_MENU_ROW is allowed.
func (s *scope) callMenuBody(items, user uintptr, menu *ui.MenuItems) (childStatus int32) {
	if items == 0 {
		return statusOK
	}
	if s.depth >= maxDepth {
		stats.rejectedLimit.Add(1)
		return statusLimit
	}
	if !s.inst.enter() {
		stats.rejectedInactive.Add(1)
		stats.callsAfterStop.Add(1)
		return statusNotActive
	}
	s.depth++
	if d := int64(s.depth); d > stats.maxDepth.Load() {
		stats.maxDepth.Store(d)
	}
	stats.childCallbacks.Add(1)
	saved := s.menu
	s.menu = menu
	func() {
		defer guard(&childStatus, "menu")
		childStatus = callTwo(items, s.ctx, uint64(user))
	}()
	s.menu = saved
	dangling := s.rejectPendingLayout()
	if s.rejectPendingStyle() {
		dangling = true
	}
	if s.rejectPendingKey() {
		dangling = true
	}
	if s.rejectPendingFocus() {
		dangling = true
	}
	if s.rejectPendingTooltip() {
		dangling = true
	}
	if s.rejectPendingDraw() {
		dangling = true
	}
	if dangling && childStatus == statusOK {
		childStatus = statusInvalidArg
	}
	s.depth--
	s.inst.leave()
	return childStatus
}

// appThreadID is the kernel thread id of the caller, or 0 where the platform
// has no portable form of it.
func appThreadID() int64 { return app.ThreadID() }
