//go:build darwin || linux

package capi

import (
	"testing"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// TestAnimationCallbackPanicReleasesLease checks that a callback which leaves
// by panic still returns its paint lease. The host must not keep inFlight or
// Leases raised after the abnormal exit.
func TestAnimationCallbackPanicReleasesLease(t *testing.T) {
	var i Instance
	i.owner = 7
	i.lifecycleGen.Store(1)
	i.active.Store(true)
	i.animations = map[uint32]*animationEntry{
		1: {
			key:        1,
			version:    1,
			mode:       animateNextFrame,
			callback:   0x1234,
			user:       0x5678,
			owner:      7,
			generation: 1,
			firstPaint: 1,
		},
	}
	d := &ui.DrawContext{Canvas: &gfx.Canvas{}}

	oldCallSix := callSixFn
	callSixFn = func(_ uintptr, _, _, _, _, _, _ uint64) int32 {
		panic("callback abnormal exit")
	}
	t.Cleanup(func() { callSixFn = oldCallSix })

	before := stats.leases.Load()
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		i.paintAnimations(d)
	}()
	if !panicked {
		t.Fatal("callback panic did not propagate")
	}
	i.leaseMu.Lock()
	inFlight := i.inFlight
	i.leaseMu.Unlock()
	if inFlight != 0 {
		t.Fatalf("inFlight = %d after callback panic, want 0", inFlight)
	}
	if after := stats.leases.Load(); after != before {
		t.Fatalf("Leases = %d after callback panic, want %d", after, before)
	}
}
