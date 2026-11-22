package maps_test

import (
	"sync"
	"testing"

	"github.com/vnafikov/common/maps"
)

func TestRWMutexMap_Store_Load(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	m.Store("a", 1)
	value, ok := m.Load("a")
	if !ok || value != 1 {
		t.Errorf(`Load("a") = (%d, %t), want (1, true)`, value, ok)
	}

	value, ok = m.Load("missing")
	if ok || value != 0 {
		t.Errorf(`Load("missing") = (%d, %t), want (0, false)`, value, ok)
	}

	m = maps.NewRWMutexMap[string, int](0)
	m.Store("b", 2)
	value, ok = m.Load("b")
	if !ok || value != 2 {
		t.Errorf(`Load("b") = (%d, %t), want (2, true)`, value, ok)
	}
}

func TestRWMutexMap_Clear(t *testing.T) {
	t.Parallel()

	m := maps.NewRWMutexMap[string, int](2)
	m.Store("a", 1)
	m.Store("b", 2)
	m.Clear()
	if got := m.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}

	value, ok := m.Load("a")
	if ok || value != 0 {
		t.Errorf(`Load("a") = (%d, %t), want (0, false)`, value, ok)
	}
}

func TestRWMutexMap_LoadOrStore(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	actual, loaded := m.LoadOrStore("a", 1)
	if loaded || actual != 1 {
		t.Errorf(`LoadOrStore("a", 1) = (%d, %t), want (1, false)`, actual, loaded)
	}

	actual, loaded = m.LoadOrStore("a", 2)
	if !loaded || actual != 1 {
		t.Errorf(`LoadOrStore("a", 2) = (%d, %t), want (1, true)`, actual, loaded)
	}

	actual, loaded = m.LoadOrStore("b", 3)
	if loaded || actual != 3 {
		t.Errorf(`LoadOrStore("b", 3) = (%d, %t), want (3, false)`, actual, loaded)
	}
}

func TestRWMutexMap_LoadAndDelete(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	m.Store("a", 1)
	value, loaded := m.LoadAndDelete("a")
	if !loaded || value != 1 {
		t.Errorf(`LoadAndDelete("a") = (%d, %t), want (1, true)`, value, loaded)
	}

	value, ok := m.Load("a")
	if ok || value != 0 {
		t.Errorf(`Load("a") = (%d, %t), want (0, false)`, value, ok)
	}
}

func TestRWMutexMap_Delete(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	m.Store("a", 1)
	m.Delete("a")
	value, ok := m.Load("a")
	if ok || value != 0 {
		t.Errorf(`Load("a") = (%d, %t), want (0, false)`, value, ok)
	}
}

func TestRWMutexMap_Swap(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	previous, loaded := m.Swap("a", 1)
	if loaded || previous != 0 {
		t.Errorf(`Swap("a", 1) = (%d, %t), want (0, false)`, previous, loaded)
	}

	previous, loaded = m.Swap("a", 2)
	if !loaded || previous != 1 {
		t.Errorf(`Swap("a", 2) = (%d, %t), want (1, true)`, previous, loaded)
	}

	value, ok := m.Load("a")
	if !ok || value != 2 {
		t.Errorf(`Load("a") = (%d, %t), want (2, true)`, value, ok)
	}
}

func TestRWMutexMap_Range(t *testing.T) {
	t.Parallel()

	seeds := map[string]int{"a": 1, "b": 2, "c": 3}
	seedCount := len(seeds)
	m := maps.NewRWMutexMap[string, int](seedCount)
	for key, value := range seeds {
		m.Store(key, value)
	}
	seen := make(map[string]int)
	m.Range(func(key string, value int) bool {
		seen[key] = value
		return true
	})
	seenCount := len(seen)
	if seenCount != seedCount {
		t.Errorf("Range visited %d items, want %d", seenCount, seedCount)
	}

	for key, want := range seeds {
		if got := seen[key]; got != want {
			t.Errorf("seen[%q] = %d, want %d", key, got, want)
		}
	}
}

func TestRWMutexMap_RangeStopsWhenCallbackReturnsFalse(t *testing.T) {
	t.Parallel()

	m := maps.NewRWMutexMap[int, int](2)
	m.Store(1, 1)
	m.Store(2, 2)
	count := 0
	m.Range(func(_, _ int) bool {
		count++
		return false
	})
	if count != 1 {
		t.Errorf("Range callback called %d times, want 1", count)
	}
}

func TestRWMutexMap_Len(t *testing.T) {
	t.Parallel()

	var m maps.RWMutexMap[string, int]
	if got := m.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}

	m.Store("a", 1)
	m.Store("b", 1)
	if got := m.Len(); got != 2 {
		t.Errorf("Len() = %d, want 2", got)
	}
}

func TestRWMutexMap_ConcurrentAccess(t *testing.T) {
	t.Parallel()

	const goroutineCount = 50
	const iterationCount = 1000
	m := maps.NewRWMutexMap[int, int](100)
	wg := new(sync.WaitGroup)
	for id := range goroutineCount {
		wg.Go(func() {
			for i := range iterationCount {
				key := id*iterationCount + i
				m.Store(key, i)
				value, ok := m.Load(key)
				if !ok || value != i {
					t.Errorf("Load(%d) = (%d, %t), want (%d, true)", key, value, ok, i)
				}
			}
		})
	}
	wg.Wait()

	if got, want := m.Len(), goroutineCount*iterationCount; got != want {
		t.Errorf("Len() = %d, want %d", got, want)
	}
}

func TestNewRWMutexMap(t *testing.T) {
	t.Parallel()

	m := maps.NewRWMutexMap[int, int](5)
	if got := m.Len(); got != 0 {
		t.Errorf("Len() = %d, want 0", got)
	}
}
