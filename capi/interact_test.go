//go:build darwin || linux

package capi_test

import (
	"testing"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/capi"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
)

func openInteractLibrary(t *testing.T) library {
	t.Helper()
	lib, err := openLibrary(interactClientPath)
	if err != nil {
		t.Fatalf("open interaction client: %v", err)
	}
	t.Cleanup(lib.close)
	return lib
}

func interactSym(t *testing.T, lib library, name string) uintptr {
	t.Helper()
	sym, err := lib.symbol(name)
	if err != nil {
		t.Fatalf("interaction client symbol %s: %v", name, err)
	}
	return sym
}

func interactCall(t *testing.T, lib library, name string, instance uintptr, a, b uint64) int32 {
	t.Helper()
	return callPlugin(interactSym(t, lib, name), instance, a, b)
}

func interactMount(t *testing.T, lib library) *capi.Instance {
	t.Helper()
	slot, err := capi.Mount(lib.entry)
	if err != nil {
		t.Fatalf("Mount interaction client: %v", err)
	}
	t.Cleanup(func() { _ = slot.Close() })
	return slot
}

func interactStat(t *testing.T, lib library, instance uintptr, which uint32) int {
	t.Helper()
	return int(interactCall(t, lib, "viva_interact_stat", instance, uint64(which), 0))
}

func interactState(t *testing.T, lib library, instance uintptr, which uint32) uint32 {
	t.Helper()
	return uint32(interactCall(t, lib, "viva_interact_state", instance, uint64(which), 0))
}

func openInteractDriver(t *testing.T, view func()) (*app.Driver, *ui.Page) {
	t.Helper()
	page := ui.NewPage(ui.PageConfig{View: view})
	cfg := app.Config{Width: 520, Height: 420, Invalidator: new(app.Invalidator)}
	driver, err := app.NewDriver(desktop.Configure(page, cfg), nil)
	if err != nil {
		t.Fatalf("NewDriver: %v", err)
	}
	t.Cleanup(driver.Close)
	return driver, page
}

func accessNodeByLabel(t *testing.T, nodes []app.AccessNode, label string) app.AccessNode {
	t.Helper()
	for _, node := range nodes {
		if node.Label == label {
			return node
		}
	}
	t.Fatalf("accessibility node %q missing; nodes: %+v", label, nodes)
	return app.AccessNode{}
}

func TestInteractKeyFocusKeyboardStateAndRole(t *testing.T) {
	lib := openInteractLibrary(t)
	slot := interactMount(t, lib)
	driver, page := openInteractDriver(t, func() {
		ui.Column().Fill().Pad(16).Gap(8).Children(func() { slot.View() })
	})
	instance := slot.InstancePointer()
	stat := func(which uint32) int { return interactStat(t, lib, 0, which) }

	snap := driver.Snapshot()
	hitA := hitOf(t, snap, "Interact A")
	hitB := hitOf(t, snap, "Interact B")
	if hitA.ID.IsZero() || hitB.ID.IsZero() || hitA.ID == hitB.ID {
		t.Fatalf("control identities: A=%v B=%v", hitA.ID, hitB.ID)
	}

	nodes := driver.Accessibility()
	nodeA := accessNodeByLabel(t, nodes, "Interact A")
	nodeB := accessNodeByLabel(t, nodes, "Interact B")
	if nodeA.Role != gfx.RoleButton || nodeB.Role != gfx.RoleSlider {
		t.Fatalf("roles: A=%v B=%v", nodeA.Role, nodeB.Role)
	}
	if !nodeA.Focusable || !nodeB.Focusable {
		t.Fatalf("controls must be focusable: A=%+v B=%+v", nodeA, nodeB)
	}

	if got := interactState(t, lib, instance, 0); got != 0 {
		t.Fatalf("initial state A = %#x, want 0", got)
	}
	centerA := gfx.Point{X: hitA.Bounds.X + hitA.Bounds.Width/2, Y: hitA.Bounds.Y + hitA.Bounds.Height/2}

	if err := driver.Move(centerA.X, centerA.Y); err != nil {
		t.Fatalf("Move: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after move: %v", err)
	}
	if got := interactState(t, lib, instance, 0); got&uint32(capiStateHovered) == 0 {
		t.Fatalf("state A after hover = %#x, want hovered", got)
	}

	if err := driver.Press(centerA.X, centerA.Y, gfx.PointerButtonPrimary); err != nil {
		t.Fatalf("Press: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after press: %v", err)
	}
	if got := interactState(t, lib, instance, 0); got&(uint32(capiStateHovered)|uint32(capiStatePressed)) !=
		uint32(capiStateHovered)|uint32(capiStatePressed) {
		t.Fatalf("state A after press = %#x, want hovered|pressed", got)
	}

	if err := driver.Release(centerA.X, centerA.Y, gfx.PointerButtonPrimary); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after release: %v", err)
	}
	if got := interactState(t, lib, instance, 0); got&uint32(capiStatePressed) != 0 {
		t.Fatalf("state A after release = %#x, still pressed", got)
	}
	if got := interactState(t, lib, instance, 0); got&uint32(capiStateFocused) == 0 {
		t.Fatalf("state A after click = %#x, want focused", got)
	}
	if stat(0) != 1 || stat(1) != 0 || stat(2) != 11 || stat(3) != 1 || stat(4) != 1 || stat(19) != 0 {
		t.Fatalf("focus after click: gained=%d lost=%d key=%d owner=%d gen=%d bad=%d",
			stat(0), stat(1), stat(2), stat(3), stat(4), stat(19))
	}
	if node := accessNodeByLabel(t, driver.Accessibility(), "Interact A"); !node.Focused {
		t.Fatalf("accessibility A not focused after click: %+v", node)
	}

	// An unhandled Tab leaves focus traversal alone and moves to B.
	if err := driver.Key(gfx.KeyTab, 0); err != nil {
		t.Fatalf("Key Tab: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after Tab: %v", err)
	}
	if stat(5) != 1 || stat(6) != int(gfx.KeyTab) || stat(7) != 0 || stat(10) != 1 || stat(11) != 1 {
		t.Fatalf("key callback after Tab: events=%d code=%d mods=%d owner=%d gen=%d",
			stat(5), stat(6), stat(7), stat(10), stat(11))
	}
	if stat(0) != 2 || stat(1) != 1 || stat(2) != 12 {
		t.Fatalf("focus after Tab: gained=%d lost=%d last=%d", stat(0), stat(1), stat(2))
	}
	if node := accessNodeByLabel(t, driver.Accessibility(), "Interact B"); !node.Focused {
		t.Fatalf("accessibility B not focused after Tab: %+v", node)
	}
	if got := interactState(t, lib, instance, 1); got&uint32(capiStateFocused) == 0 {
		t.Fatalf("state B after Tab = %#x, want focused", got)
	}

	// A handled key stays with the control and does not move focus.
	if got := interactCall(t, lib, "viva_interact_set_key_mode", instance, 1, 0); got != 0 {
		t.Fatalf("set key mode: %s", capi.Status(got))
	}
	if err := driver.Key(gfx.KeyTab, gfx.ModifierShift); err != nil {
		t.Fatalf("Key Shift+Tab: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after handled Tab: %v", err)
	}
	if stat(5) != 2 || stat(6) != int(gfx.KeyTab) || stat(7) != int(gfx.ModifierShift) {
		t.Fatalf("handled Tab callback: events=%d code=%d mods=%d", stat(5), stat(6), stat(7))
	}
	if stat(0) != 2 || stat(1) != 1 {
		t.Fatalf("handled Tab moved focus: gained=%d lost=%d", stat(0), stat(1))
	}
	if node := accessNodeByLabel(t, driver.Accessibility(), "Interact B"); !node.Focused {
		t.Fatalf("accessibility B lost focus after handled Tab: %+v", node)
	}

	// Printable text reaches the same callback as Key=0 and Text. Route the
	// event through the page's key path with the control's hit as target.
	result, ok := page.RouteKey(gfx.KeyEvent{
		Key:       gfx.KeyUnknown,
		Modifiers: gfx.ModifierShift,
		Target:    hitB.ID,
		Text:      "x",
	})
	if !ok || !result.Handled {
		t.Fatalf("text RouteKey: ok=%v handled=%v", ok, result.Handled)
	}
	if stat(5) != 3 || stat(6) != 0 || stat(7) != int(gfx.ModifierShift) || stat(8) != 1 || stat(9) != 'x' {
		t.Fatalf("text callback: events=%d code=%d mods=%d len=%d first=%d",
			stat(5), stat(6), stat(7), stat(8), stat(9))
	}

	// A focus or control registration quoting the previous generation is
	// refused and declares nothing.
	if got := interactCall(t, lib, "viva_interact_set_probe", instance, 1, 0); got != 0 {
		t.Fatalf("set probe: %s", capi.Status(got))
	}
	slot.Invalidate()
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint with stale probe: %v", err)
	}
	staleFocus := interactStat(t, lib, instance, 16)
	staleControl := interactStat(t, lib, instance, 17)
	if staleFocus != int(capi.StatusStaleCtx) || staleControl != int(capi.StatusStaleCtx) {
		t.Fatalf("stale probe: focus=%s control=%s", capi.Status(staleFocus), capi.Status(staleControl))
	}
	if got := interactCall(t, lib, "viva_interact_set_probe", instance, 0, 0); got != 0 {
		t.Fatalf("clear probe: %s", capi.Status(got))
	}

	// Disabling unloads the plugin: no focus or key callback reaches it again.
	if got := interactCall(t, lib, "viva_interact_reset_stats", instance, 0, 0); got != 0 {
		t.Fatalf("reset stats: %s", capi.Status(got))
	}
	if err := slot.Disable(); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after disable: %v", err)
	}
	if stat(0) != 0 || stat(1) != 0 || stat(5) != 0 {
		t.Fatalf("callbacks after disable: gained=%d lost=%d keys=%d", stat(0), stat(1), stat(5))
	}
}

const (
	capiStateHovered      = 1 << 0
	capiStatePressed      = 1 << 1
	capiStateFocused      = 1 << 2
	capiStateFocusVisible = 1 << 3
	capiStateDisabled     = 1 << 4
)

func TestInteractStableKeysIsolatedAcrossInstances(t *testing.T) {
	lib := openInteractLibrary(t)
	slotA := interactMount(t, lib)
	slotB := interactMount(t, lib)
	driver, _ := openInteractDriver(t, func() {
		ui.Column().Fill().Pad(16).Gap(8).Children(func() {
			slotA.View()
			slotB.View()
		})
	})

	collect := func() (map[string]gfx.ID, map[string]gfx.ID) {
		snap := driver.Snapshot()
		idsA := map[string]gfx.ID{}
		idsB := map[string]gfx.ID{}
		for _, hit := range snap.Hits {
			if hit.IsLabel || hit.Backdrop {
				continue
			}
			switch hit.Label {
			case "Interact A", "Interact B":
				if _, exists := idsA[hit.Label]; !exists {
					idsA[hit.Label] = hit.ID
				} else if _, exists := idsB[hit.Label]; !exists {
					idsB[hit.Label] = hit.ID
				} else {
					t.Fatalf("more than two hits for %q", hit.Label)
				}
			}
		}
		return idsA, idsB
	}

	a1, b1 := collect()
	for _, label := range []string{"Interact A", "Interact B"} {
		if a1[label].IsZero() || b1[label].IsZero() {
			t.Fatalf("missing %q hits: first=%v second=%v (all: %v)", label, a1[label], b1[label], labels(driver.Snapshot()))
		}
		if a1[label] == b1[label] {
			t.Fatalf("%q shares identity across two plugin instances: %v", label, a1[label])
		}
	}

	// Redrawing an instance (moving its Memo revision) keeps its explicit
	// string-keyed controls at the same identities.
	slotA.Invalidate()
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after invalidate: %v", err)
	}
	a2, b2 := collect()
	for _, label := range []string{"Interact A", "Interact B"} {
		if a2[label] != a1[label] || b2[label] != b1[label] {
			t.Fatalf("%q identities moved across repaint: A %v->%v B %v->%v",
				label, a1[label], a2[label], b1[label], b2[label])
		}
	}
}

func TestInteractDeferredCancelledAndUnloaded(t *testing.T) {
	lib := openInteractLibrary(t)
	slot := interactMount(t, lib)
	driver, _ := openInteractDriver(t, func() {
		ui.Column().Fill().Pad(16).Gap(8).Children(func() { slot.View() })
	})
	instance := slot.InstancePointer()
	generation := slot.Generation()
	stat := func(which uint32) int { return interactStat(t, lib, 0, which) }

	// Scheduled from outside a draw: token is returned and the callback runs
	// after the next draw, with the owner and generation it was given.
	if got := interactCall(t, lib, "viva_interact_after", instance, 0, 0); got != 0 {
		t.Fatalf("schedule deferred: %s", capi.Status(got))
	}
	if interactCall(t, lib, "viva_interact_has_token", instance, 0, 0) != 1 {
		t.Fatal("schedule deferred returned no token")
	}
	if stat(12) != 0 {
		t.Fatalf("deferred ran before paint: %d", stat(12))
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint deferred: %v", err)
	}
	if stat(12) != 1 || stat(13) != 1 || stat(14) != 1 || stat(15) != 1 {
		t.Fatalf("deferred run: runs=%d owner=%d gen=%d token=%d",
			stat(12), stat(13), stat(14), stat(15))
	}

	// Cancelling is idempotent and a cancelled token never runs.
	if got := interactCall(t, lib, "viva_interact_reset_stats", instance, 0, 0); got != 0 {
		t.Fatalf("reset stats: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_after", instance, 1, 0); got != 0 {
		t.Fatalf("schedule cancellable: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_cancel", instance, 1, 0); got != 0 {
		t.Fatalf("cancel: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_cancel", instance, 1, 0); got != 0 {
		t.Fatalf("second cancel: %s", capi.Status(got))
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after cancel: %v", err)
	}
	if stat(12) != 0 {
		t.Fatalf("cancelled deferred ran: %d", stat(12))
	}

	// Scheduled during the plugin's own draw: it runs at the end of that draw.
	if got := interactCall(t, lib, "viva_interact_reset_stats", instance, 0, 0); got != 0 {
		t.Fatalf("reset stats: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_set_draw_after", instance, 2, 0); got != 0 {
		t.Fatalf("set draw after: %s", capi.Status(got))
	}
	slot.Invalidate()
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint draw-after: %v", err)
	}
	if last := interactStat(t, lib, instance, 18); last != 0 || stat(12) != 1 {
		t.Fatalf("draw-after: status=%s runs=%d", capi.Status(last), stat(12))
	}

	// A stale generation is refused for schedule and cancel.
	if got := interactCall(t, lib, "viva_interact_reset_stats", instance, 0, 0); got != 0 {
		t.Fatalf("reset stats: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_after", instance, 3, generation+99); got != int32(capi.StatusStaleCtx) {
		t.Fatalf("stale schedule status = %s, want %s", capi.Status(got), capi.StatusStaleCtx)
	}
	if interactCall(t, lib, "viva_interact_has_token", instance, 3, 0) != 0 {
		t.Fatal("stale schedule wrote a token")
	}
	if got := interactCall(t, lib, "viva_interact_after", instance, 4, 0); got != 0 {
		t.Fatalf("schedule for stale cancel: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_cancel", instance, 4, generation+99); got != int32(capi.StatusStaleCtx) {
		t.Fatalf("stale cancel status = %s, want %s", capi.Status(got), capi.StatusStaleCtx)
	}
	if got := interactCall(t, lib, "viva_interact_cancel", instance, 4, 0); got != 0 {
		t.Fatalf("cancel after stale cancel: %s", capi.Status(got))
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint stale cancel: %v", err)
	}
	if stat(12) != 0 {
		t.Fatalf("stale-cancelled deferred ran: %d", stat(12))
	}

	// Disabling cancels pending deferred callbacks before stop/destroy.
	if got := interactCall(t, lib, "viva_interact_reset_stats", instance, 0, 0); got != 0 {
		t.Fatalf("reset stats: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_after", instance, 5, 0); got != 0 {
		t.Fatalf("schedule before disable: %s", capi.Status(got))
	}
	if err := slot.Disable(); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after disable: %v", err)
	}
	if stat(12) != 0 {
		t.Fatalf("deferred ran after disable: %d", stat(12))
	}

	// A fresh generation is a new instance; old generation requests are stale.
	if err := slot.Enable(); err != nil {
		t.Fatalf("Enable: %v", err)
	}
	newInstance := slot.InstancePointer()
	newGeneration := slot.Generation()
	if newGeneration == generation {
		t.Fatalf("Enable kept generation %d", newGeneration)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after enable: %v", err)
	}
	if got := interactCall(t, lib, "viva_interact_reset_stats", newInstance, 0, 0); got != 0 {
		t.Fatalf("reset new stats: %s", capi.Status(got))
	}
	if got := interactCall(t, lib, "viva_interact_after", newInstance, 6, generation); got != int32(capi.StatusStaleCtx) {
		t.Fatalf("old generation schedule = %s, want %s", capi.Status(got), capi.StatusStaleCtx)
	}
	if interactCall(t, lib, "viva_interact_has_token", newInstance, 6, 0) != 0 {
		t.Fatal("old generation schedule wrote a token")
	}
	if got := interactCall(t, lib, "viva_interact_cancel", newInstance, 5, generation); got != int32(capi.StatusStaleCtx) {
		t.Fatalf("old generation cancel = %s, want %s", capi.Status(got), capi.StatusStaleCtx)
	}
	if got := interactCall(t, lib, "viva_interact_after", newInstance, 7, 0); got != 0 {
		t.Fatalf("new generation schedule: %s", capi.Status(got))
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint new generation: %v", err)
	}
	if got := interactStat(t, lib, 0, 12); got != 1 {
		t.Fatalf("new generation deferred runs = %d, want 1", got)
	}
	if got := interactStat(t, lib, 0, 13); got != 1 {
		t.Fatalf("new generation deferred owner check = %d", got)
	}
	if got := interactStat(t, lib, 0, 14); got != 1 {
		t.Fatalf("new generation deferred gen check = %d", got)
	}

	// After Close the owner is gone from the registry and its call cannot even
	// schedule, let alone reach the unloaded plugin.
	if got := interactCall(t, lib, "viva_interact_reset_stats", newInstance, 0, 0); got != 0 {
		t.Fatalf("reset before close: %s", capi.Status(got))
	}
	if err := slot.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if got := interactCall(t, lib, "viva_interact_after_after_close", 0, 0, 0); got != int32(capi.StatusStaleCtx) {
		t.Fatalf("schedule after close = %s, want %s", capi.Status(got), capi.StatusStaleCtx)
	}
	if err := driver.Paint(); err != nil {
		t.Fatalf("Paint after close: %v", err)
	}
	if got := interactStat(t, lib, 0, 12); got != 0 {
		t.Fatalf("deferred ran after close: %d", got)
	}
}
