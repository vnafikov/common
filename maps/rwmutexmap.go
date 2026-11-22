package maps

import "sync"

type RWMutexMap[K comparable, V any] struct {
	m  map[K]V
	mu sync.RWMutex
}

func (m *RWMutexMap[K, V]) Load(key K) (value V, ok bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	value, ok = m.m[key]
	return value, ok
}

func (m *RWMutexMap[K, V]) Store(key K, value V) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.m == nil {
		m.m = map[K]V{key: value}
		return
	}

	m.m[key] = value
}

func (m *RWMutexMap[K, V]) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()

	clear(m.m)
}

func (m *RWMutexMap[K, V]) LoadOrStore(key K, value V) (actual V, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.m == nil {
		m.m = map[K]V{key: value}
		return value, false
	}

	if actual, loaded = m.m[key]; loaded {
		return actual, true
	}

	m.m[key] = value
	return value, false
}

func (m *RWMutexMap[K, V]) LoadAndDelete(key K) (value V, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	value, loaded = m.m[key]
	if loaded {
		delete(m.m, key)
	}
	return value, loaded
}

func (m *RWMutexMap[K, V]) Delete(key K) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.m, key)
}

func (m *RWMutexMap[K, V]) Swap(key K, value V) (previous V, loaded bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.m == nil {
		m.m = map[K]V{key: value}
		return previous, false
	}

	previous, loaded = m.m[key]
	m.m[key] = value
	return previous, loaded
}

func (m *RWMutexMap[K, V]) Range(f func(key K, value V) bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for key, value := range m.m {
		if !f(key, value) {
			return
		}
	}
}

func (m *RWMutexMap[K, V]) Len() int {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return len(m.m)
}

func NewRWMutexMap[K comparable, V any](capacity int) RWMutexMap[K, V] {
	return RWMutexMap[K, V]{m: make(map[K]V, capacity)}
}
