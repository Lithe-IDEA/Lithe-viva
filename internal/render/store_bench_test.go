package render

import (
	"testing"

	"github.com/vivaui/viva/internal/scene"
)

// Appending one shape to a large scene must stay a suffix update, not a full
// rebuild of every instance.
func BenchmarkStoreAppendTail(b *testing.B) {
	graph := scene.NewWithCapacity(10_001)
	for index := 0; index < 10000; index++ {
		graph.AddRectangle(graph.Root(), scene.Rect{X: float32(index)}, scene.Color{Alpha: 1})
	}
	var store Store
	if _, err := store.Apply(graph.DrainChanges(nil)); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		graph.AddRectangle(graph.Root(), scene.Rect{X: 1}, scene.Color{Alpha: 1})
		update, err := store.Apply(graph.DrainChanges(nil))
		if err != nil || update.Rebuild {
			b.Fatalf("append update = %+v, err %v", update, err)
		}
	}
}

// Deleting one instance from the middle of a large page and appending another
// in the same batch compacts the list and sends the suffix from the deleted
// instance, rather than re-flattening the page.
func BenchmarkStoreDeleteAndAppend(b *testing.B) {
	graph := scene.NewWithCapacity(10_001)
	var id scene.ID
	for index := 0; index < 10000; index++ {
		next, _ := graph.AddRectangle(graph.Root(), scene.Rect{X: float32(index)}, scene.Color{Alpha: 1})
		if index == 5000 {
			id = next
		}
	}
	var store Store
	if _, err := store.Apply(graph.DrainChanges(nil)); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if !graph.Remove(id) {
			b.Fatal("remove failed")
		}
		next, ok := graph.AddRectangle(graph.Root(), scene.Rect{X: 1}, scene.Color{Alpha: 1})
		if !ok {
			b.Fatal("add failed")
		}
		id = next
		update, err := store.Apply(graph.DrainChanges(nil))
		if err != nil || update.Rebuild {
			b.Fatalf("delete and append update = %+v, err %v", update, err)
		}
	}
}

// Deleting one instance from a large page compacts the retained list and
// publishes a suffix shrink instead of re-flattening it.
func BenchmarkStoreDeleteShrink(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		graph := scene.NewWithCapacity(10_001)
		var id scene.ID
		for index := 0; index < 10000; index++ {
			next, _ := graph.AddRectangle(graph.Root(), scene.Rect{X: float32(index)}, scene.Color{Alpha: 1})
			if index == 5000 {
				id = next
			}
		}
		var store Store
		if _, err := store.Apply(graph.DrainChanges(nil)); err != nil {
			b.Fatal(err)
		}
		graph.Remove(id)
		changes := graph.DrainChanges(nil)
		b.StartTimer()
		update, err := store.Apply(changes)
		if err != nil || update.Rebuild || !update.Shrink {
			b.Fatalf("delete update = %+v, err %v", update, err)
		}
	}
}

// Time just the insertion batch. Restore the same page outside the timer so
// every run moves the same suffix, even when the benchmark runs for longer.
func BenchmarkStoreMiddleInsertRun(b *testing.B) {
	const count, run = 9_000, 200
	const at = count / 2
	graph := scene.NewWithCapacity(count + run + 1)
	root := graph.Root()
	for index := range count {
		graph.AddRectangle(root, scene.Rect{X: float32(index)}, scene.Color{Alpha: 1})
	}
	var store Store
	changes := graph.DrainChanges(nil)
	if _, err := store.Apply(changes); err != nil {
		b.Fatal(err)
	}
	anchor := store.Rectangles()[at-1].ID
	b.ReportAllocs()
	for b.Loop() {
		b.StopTimer()
		previous := anchor
		for index := range run {
			id, ok := graph.InsertRoundedRectangle(root, previous, scene.Rect{X: float32(index)}, scene.Color{Alpha: 1}, 0)
			if !ok {
				b.Fatal("insert failed")
			}
			previous = id
		}
		changes = graph.DrainChanges(changes[:0])
		b.StartTimer()
		update, err := store.Apply(changes)
		b.StopTimer()
		if err != nil || update != (Update{First: at, Count: count + run - at}) || len(store.Rectangles()) != count+run {
			b.Fatalf("insert run: %+v, %v", update, err)
		}
		for _, change := range changes {
			if !graph.Remove(change.ID) {
				b.Fatal("remove failed")
			}
		}
		changes = graph.DrainChanges(changes[:0])
		if _, err := store.Apply(changes); err != nil || len(store.Rectangles()) != count {
			b.Fatalf("restore page: %d instances, %v", len(store.Rectangles()), err)
		}
		b.StartTimer()
	}
}
