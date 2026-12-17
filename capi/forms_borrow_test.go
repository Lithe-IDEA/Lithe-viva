//go:build darwin || linux || windows

package capi

import (
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func pinnedBytes(snapshot *borrowedSnapshot) string {
	if snapshot == nil || snapshot.length() == 0 {
		return ""
	}
	return string(unsafe.Slice((*byte)(unsafe.Pointer(snapshot.ptr())), int(snapshot.length())))
}

func TestBorrowArenaSnapshotSurvivesGCAndReleases(t *testing.T) {
	base := liveBorrowPins.Load()
	value := "Ada 你好 " + strings.Repeat("z", 64)
	var arena borrowArena
	defer arena.release()

	first, code := arena.snapshot(value)
	if code != statusOK || first == nil {
		t.Fatalf("first snapshot = %v, %s", first, Status(code))
	}
	firstPtr := first.ptr()
	if first.length() != uint32(len(value)) || pinnedBytes(first) != value {
		t.Fatalf("first snapshot = len %d %q, want %q", first.length(), pinnedBytes(first), value)
	}
	if got := liveBorrowPins.Load(); got != base+1 {
		t.Fatalf("live pins after first snapshot = %d, want %d", got, base+1)
	}
	for i := 0; i < 16; i++ {
		runtime.GC()
		if first.ptr() != firstPtr {
			t.Fatalf("first snapshot moved after GC %d: %#x -> %#x", i, firstPtr, first.ptr())
		}
		if got := pinnedBytes(first); got != value {
			t.Fatalf("first snapshot after GC %d = %q, want %q", i, got, value)
		}
		runtime.KeepAlive(first)
	}

	second, code := arena.snapshot(value)
	if code != statusOK || second == nil {
		t.Fatalf("second snapshot = %v, %s", second, Status(code))
	}
	if second.ptr() == 0 || second.ptr() == firstPtr {
		t.Fatalf("repeated read did not get an independent snapshot: first=%#x second=%#x", firstPtr, second.ptr())
	}
	runtime.GC()
	if got := pinnedBytes(first); got != value {
		t.Fatalf("first snapshot after second read and GC = %q, want %q", got, value)
	}
	if got := pinnedBytes(second); got != value {
		t.Fatalf("second snapshot = %q, want %q", got, value)
	}
	if got := liveBorrowPins.Load(); got != base+2 {
		t.Fatalf("live pins after two snapshots = %d, want %d", got, base+2)
	}

	arena.release()
	arena.release()
	if first.ptr() != 0 || first.length() != 0 || second.ptr() != 0 || second.length() != 0 {
		t.Fatalf("released snapshots still expose data: first=%#x/%d second=%#x/%d",
			first.ptr(), first.length(), second.ptr(), second.length())
	}
	if len(arena.spans) != 0 || arena.total != 0 {
		t.Fatalf("released arena retained spans=%d total=%d", len(arena.spans), arena.total)
	}
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after release = %d, want %d", got, base)
	}
}

func TestBorrowArenaEmptyValueTakesNoSnapshot(t *testing.T) {
	base := liveBorrowPins.Load()
	var arena borrowArena
	defer arena.release()
	snapshot, code := arena.snapshot("")
	if code != statusOK || snapshot != nil {
		t.Fatalf("empty snapshot = %v, %s; want nil, ok", snapshot, Status(code))
	}
	if len(arena.spans) != 0 || arena.total != 0 {
		t.Fatalf("empty snapshot retained spans=%d total=%d", len(arena.spans), arena.total)
	}
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after empty snapshot = %d, want %d", got, base)
	}
}

func TestBorrowArenaSnapshotCountLimit(t *testing.T) {
	base := liveBorrowPins.Load()
	var arena borrowArena
	defer arena.release()

	snapshots := make([]*borrowedSnapshot, 0, maxBorrowSpans)
	for i := 0; i < maxBorrowSpans; i++ {
		snapshot, code := arena.snapshot("x")
		if code != statusOK || snapshot == nil {
			t.Fatalf("snapshot %d = %v, %s; want ok", i+1, snapshot, Status(code))
		}
		snapshots = append(snapshots, snapshot)
	}
	if got := len(arena.spans); got != maxBorrowSpans {
		t.Fatalf("snapshot count at cap = %d, want %d", got, maxBorrowSpans)
	}
	if got := arena.total; got != maxBorrowSpans {
		t.Fatalf("borrowed bytes at snapshot cap = %d, want %d", got, maxBorrowSpans)
	}
	if got := liveBorrowPins.Load(); got != base+maxBorrowSpans {
		t.Fatalf("live pins at snapshot cap = %d, want %d", got, base+maxBorrowSpans)
	}

	// An empty read creates no snapshot and must stay free even at the cap.
	if empty, code := arena.snapshot(""); code != statusOK || empty != nil {
		t.Fatalf("empty snapshot at cap = %v, %s; want nil, ok", empty, Status(code))
	}

	rejected, code := arena.snapshot("y")
	if code != statusLimit || rejected != nil {
		t.Fatalf("snapshot past cap = %v, %s; want nil, limit", rejected, Status(code))
	}
	if got := len(arena.spans); got != maxBorrowSpans {
		t.Fatalf("snapshot count after rejection = %d, want %d", got, maxBorrowSpans)
	}
	if got := arena.total; got != maxBorrowSpans {
		t.Fatalf("borrowed bytes after rejection = %d, want %d", got, maxBorrowSpans)
	}
	if got := liveBorrowPins.Load(); got != base+maxBorrowSpans {
		t.Fatalf("live pins after rejection = %d, want %d", got, base+maxBorrowSpans)
	}
	for i, snapshot := range snapshots {
		if snapshot.ptr() == 0 || pinnedBytes(snapshot) != "x" {
			t.Fatalf("snapshot %d corrupted at cap: ptr=%#x value=%q", i+1, snapshot.ptr(), pinnedBytes(snapshot))
		}
	}

	arena.release()
	arena.release()
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after releasing %d snapshots = %d, want %d", maxBorrowSpans, got, base)
	}
	for i, snapshot := range snapshots {
		if snapshot.ptr() != 0 || snapshot.length() != 0 {
			t.Fatalf("released snapshot %d still exposes data: ptr=%#x len=%d", i+1, snapshot.ptr(), snapshot.length())
		}
	}
}

func TestBorrowArenaByteBudgetLimits(t *testing.T) {
	base := liveBorrowPins.Load()
	var arena borrowArena
	defer arena.release()

	tooBig := strings.Repeat("a", maxBorrowBytes+1)
	if snapshot, code := arena.snapshot(tooBig); code != statusLimit || snapshot != nil {
		t.Fatalf("oversize snapshot = %v, %s; want nil, limit", snapshot, Status(code))
	}
	if len(arena.spans) != 0 || arena.total != 0 || liveBorrowPins.Load() != base {
		t.Fatalf("oversize snapshot left state: spans=%d total=%d pins=%d",
			len(arena.spans), arena.total, liveBorrowPins.Load())
	}

	chunks := maxScopeBorrowBytes / maxBorrowBytes
	value := strings.Repeat("b", maxBorrowBytes)
	first := ""
	for i := 0; i < chunks; i++ {
		snapshot, code := arena.snapshot(value)
		if code != statusOK || snapshot == nil {
			t.Fatalf("chunk %d = %v, %s; want ok", i+1, snapshot, Status(code))
		}
		if i == 0 {
			first = pinnedBytes(snapshot)
		}
	}
	if arena.total != maxScopeBorrowBytes {
		t.Fatalf("borrowed bytes = %d, want %d", arena.total, maxScopeBorrowBytes)
	}
	if got := liveBorrowPins.Load(); got != base+int64(chunks) {
		t.Fatalf("live pins at byte budget = %d, want %d", got, base+int64(chunks))
	}

	if snapshot, code := arena.snapshot("c"); code != statusLimit || snapshot != nil {
		t.Fatalf("snapshot over byte budget = %v, %s; want nil, limit", snapshot, Status(code))
	}
	if snapshot, code := arena.snapshot(""); code != statusOK || snapshot != nil {
		t.Fatalf("empty snapshot over byte budget = %v, %s; want nil, ok", snapshot, Status(code))
	}
	if first != value {
		t.Fatalf("first pinned chunk len = %d, want %d", len(first), len(value))
	}

	arena.release()
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after byte-budget release = %d, want %d", got, base)
	}
}

func TestPinnedEditEventPinsAndReleases(t *testing.T) {
	base := liveBorrowPins.Load()
	value := "你好 Ada"
	pinned := newPinnedEditEvent(17, editSubmit, value)
	if pinned.ev == nil || pinned.ev.Size != abiSizeVivaEditEvent || pinned.ev.Key != 17 || pinned.ev.Action != editSubmit {
		t.Fatalf("edit event header = %+v", pinned.ev)
	}
	if pinned.ev.Value.Len != uint32(len(value)) || pinned.ev.Value.Data == 0 {
		t.Fatalf("edit event value span = %#x/%d, want %d bytes", pinned.ev.Value.Data, pinned.ev.Value.Len, len(value))
	}
	evPtr := uintptr(unsafe.Pointer(pinned.ev))
	valuePtr := pinned.ev.Value.Data
	if got := liveBorrowPins.Load(); got != base+2 {
		t.Fatalf("live pins with edit event and value = %d, want %d", got, base+2)
	}
	for i := 0; i < 16; i++ {
		runtime.GC()
		if uintptr(unsafe.Pointer(pinned.ev)) != evPtr || pinned.ev.Value.Data != valuePtr {
			t.Fatalf("edit event moved after GC %d: event %#x->%#x value %#x->%#x",
				i, evPtr, uintptr(unsafe.Pointer(pinned.ev)), valuePtr, pinned.ev.Value.Data)
		}
		got := string(unsafe.Slice((*byte)(unsafe.Pointer(pinned.ev.Value.Data)), int(pinned.ev.Value.Len)))
		if got != value {
			t.Fatalf("edit event value after GC %d = %q, want %q", i, got, value)
		}
		runtime.KeepAlive(pinned)
	}
	pinned.release()
	pinned.release()
	if pinned.ev != nil || pinned.value != nil {
		t.Fatalf("released edit event retained references: ev=%v value=%v", pinned.ev, pinned.value)
	}
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after edit event release = %d, want %d", got, base)
	}

	empty := newPinnedEditEvent(5, editCancel, "")
	if empty.ev == nil || empty.ev.Value.Data != 0 || empty.ev.Value.Len != 0 {
		t.Fatalf("empty edit event value = %#x/%d, want zero span", empty.ev.Value.Data, empty.ev.Value.Len)
	}
	if got := liveBorrowPins.Load(); got != base+1 {
		t.Fatalf("live pins with empty edit event = %d, want %d", got, base+1)
	}
	empty.release()
	empty.release()
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after empty edit event release = %d, want %d", got, base)
	}
}

func TestPinnedBorrowsReleaseOnEarlyExit(t *testing.T) {
	base := liveBorrowPins.Load()
	func() {
		var arena borrowArena
		defer arena.release()
		if _, code := arena.snapshot("early exit"); code != statusOK {
			t.Fatalf("snapshot on early-exit path: %s", Status(code))
		}
		pinned := newPinnedEditEvent(1, editCancel, "event")
		defer pinned.release()
		if liveBorrowPins.Load() != base+3 {
			t.Fatalf("live pins before early exit = %d, want %d", liveBorrowPins.Load(), base+3)
		}
		return
	}()
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after early exit = %d, want %d", got, base)
	}
}

func TestPinnedBorrowsReleaseOnPanic(t *testing.T) {
	base := liveBorrowPins.Load()
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic")
			}
		}()
		var arena borrowArena
		defer arena.release()
		if _, code := arena.snapshot("panic path"); code != statusOK {
			t.Fatalf("snapshot on panic path: %s", Status(code))
		}
		pinned := newPinnedEditEvent(1, editSubmit, "event")
		defer pinned.release()
		if liveBorrowPins.Load() != base+3 {
			t.Fatalf("live pins before panic = %d, want %d", liveBorrowPins.Load(), base+3)
		}
		panic("boom")
	}()
	if got := liveBorrowPins.Load(); got != base {
		t.Fatalf("live pins after panic = %d, want %d", got, base)
	}
}
