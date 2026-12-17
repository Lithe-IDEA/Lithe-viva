//go:build darwin || linux || windows

package capi

import (
	"fmt"
	"strconv"
	"strings"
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
	pendingKey    string
	hasPendingKey bool
	pendingFocus  focusValues
	hasFocus      bool

	// pendingTable is the table builder between VIVA_OP_TABLE_BEGIN and
	// VIVA_OP_TABLE_END. tableKeys are the table keys committed in this draw.
	pendingTable *tableBuilder
	tableKeys    map[uint32]struct{}

	// path is the numeric element keys from the slot root to this scope, and
	// lastKey is the key of the element most recently named by setKey. scrolls
	// maps a Scroll key declared in this scope during this draw to its handle,
	// so VIVA_OP_SCROLL_TO and VIVA_OP_SCROLL_TO_KEY can address it.
	path          []uint32
	lastKey       uint32
	lastStringKey string
	scrolls       map[string]*scrollHandle
	listSeen      map[string]bool
}

var scopes struct {
	mu   sync.RWMutex
	byID map[uint32]*scope
	next atomic.Uint64
}

// registerScope publishes s and returns the opaque context value the plugin
// receives. The low half is the slot, the high half the generation, so a slot
// number reused later never matches an old context.
func registerScope(s *scope) uint64 {
	n := scopes.next.Add(1)
	s.id = uint32(n)
	s.gen = uint32(n >> 32)
	s.ctx = uint64(s.gen)<<32 | uint64(s.id)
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
	s.abortTable()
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
	if s == nil || s.gen != gen || !s.active.Load() {
		return nil, statusStaleCtx
	}
	return s, statusOK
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
// string key is consumed and ignored, while a pending focus configuration has
// nothing to apply to and is rejected.
func (s *scope) declareKeyless() int32 {
	s.dropKey()
	if _, hasFocus := s.takeFocus(); hasFocus {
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

func (s *scope) takeFocus() (focusValues, bool) {
	if !s.hasFocus {
		return focusValues{}, false
	}
	f := s.pendingFocus
	s.pendingFocus = focusValues{}
	s.hasFocus = false
	return f, true
}

func (s *scope) callListRow(fn, user uintptr, index, key uint32) (status int32) {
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
	s.path = append(s.path, key)
	defer func() { s.path = s.path[:len(s.path)-1] }()
	if d := int64(s.depth); d > stats.maxDepth.Load() {
		stats.maxDepth.Store(d)
	}
	stats.listRows.Add(1)
	func() {
		defer guard(&status, "list row")
		status = callFour(fn, s.ctx, uint64(user), uint64(index), uint64(key))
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
	if dangling && status == statusOK {
		status = statusInvalidArg
	}
	s.depth--
	s.inst.leave()
	return status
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

func (s *scope) beginElement() int32 {
	if s.pendingTable != nil {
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
	s.lastKey = key
	s.lastStringKey = ""
	if s.hasPendingKey {
		name := s.pendingKey
		s.dropKey()
		s.lastStringKey = name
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

// noteTarget remembers the Box and enclosing path of an element named by an
// explicit string key in this draw, so a pending VIVA_OP_SCROLL_TO_KEY can
// find it while the paint still has valid Boxes. The map is cleared at the
// next draw.
func (s *scope) noteTarget(box ui.Box) {
	if s.lastStringKey == "" {
		return
	}
	name := s.lastStringKey
	s.lastStringKey = ""
	s.recordTarget(name, box)
}

// recordTarget stores a target under a key captured before a nested callback
// could overwrite lastStringKey (a List declares its rows inside its call).
func (s *scope) recordTarget(name string, box ui.Box) {
	if name == "" {
		return
	}
	if s.inst.drawTargets == nil {
		s.inst.drawTargets = make(map[string][]drawTarget, 8)
	}
	path := append([]uint32(nil), s.path...)
	s.inst.drawTargets[name] = append(s.inst.drawTargets[name], drawTarget{box: box, path: path})
}

// takeStringKey consumes the explicit string key just applied by setKey.
func (s *scope) takeStringKey() string {
	name := s.lastStringKey
	s.lastStringKey = ""
	return name
}

// targetPath is the numeric path of the element with key below the current
// scope, matching the prefix recordTarget stores for targets inside it.
func (s *scope) targetPath(key uint32) []uint32 {
	path := make([]uint32, 0, len(s.path)+1)
	path = append(path, s.path...)
	return append(path, key)
}

func pathHasPrefix(path, prefix []uint32) bool {
	if len(path) < len(prefix) {
		return false
	}
	for i := range prefix {
		if path[i] != prefix[i] {
			return false
		}
	}
	return true
}

// dropElementInputs consumes a pending key and focus when an element call is
// rejected before it becomes an element, so they cannot leak to a sibling.
func (s *scope) dropElementInputs() {
	s.dropKey()
	s.pendingFocus = focusValues{}
	s.hasFocus = false
}

// scrollElementID is the host-owned identity of a Scroll area declared in this
// scope with key. It depends only on the slot's stable mount key and the numeric
// element keys on the path, so it is stable across paints, Memo copies and
// disable/enable.
func (s *scope) scrollElementID(key uint32) string {
	return s.hostElementID("/scroll", key)
}

func (s *scope) listElementID(key uint32) string {
	return s.hostElementID("/list", key)
}

func (s *scope) hostElementID(kind string, key uint32) string {
	var b strings.Builder
	b.WriteString(s.inst.mountKey)
	b.WriteString(kind)
	for _, k := range s.path {
		b.WriteByte('/')
		b.WriteString(strconv.FormatUint(uint64(k), 10))
	}
	b.WriteByte('/')
	b.WriteString(strconv.FormatUint(uint64(key), 10))
	return b.String()
}

// relativeScrollKey names a Scroll area by the numeric element keys on the path
// from the slot root, so nested areas with the same local key never collide in
// the current scope's scroll declarations.
func (s *scope) relativeScrollKey(key uint32) string {
	var b strings.Builder
	for _, k := range s.path {
		b.WriteString(strconv.FormatUint(uint64(k), 10))
		b.WriteByte('/')
	}
	b.WriteString(strconv.FormatUint(uint64(key), 10))
	return b.String()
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
	s.path = append(s.path, s.lastKey)
	defer func() { s.path = s.path[:len(s.path)-1] }()
	if d := int64(s.depth); d > stats.maxDepth.Load() {
		stats.maxDepth.Store(d)
	}
	stats.childCallbacks.Add(1)
	func() {
		defer guard(&childStatus, "children")
		childStatus = callTwo(children, s.ctx, uint64(user))
	}()
	dangling := s.rejectPendingTable()
	if s.rejectPendingLayout() {
		dangling = true
	}
	if s.rejectPendingStyle() {
		dangling = true
	}
	if s.rejectPendingKey() {
		dangling = true
	}
	if s.rejectPendingFocus() {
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
