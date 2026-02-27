package notable_map

type NMap[K comparable, V any] struct {
	mu               reentrantMutex
	items            map[K]V
	totalKeyAccesses uint64
	newKeyInsertions uint64
}

func NewNMap[K comparable, V any]() *NMap[K, V] {
	return &NMap[K, V]{
		items: make(map[K]V),
	}
}

func (m *NMap[K, V]) Lock()   { m.mu.Lock() }
func (m *NMap[K, V]) Unlock() { m.mu.Unlock() }

func (m *NMap[K, V]) Get(key K) (V, bool) {
	m.Lock()
	defer m.Unlock()

	value, ok := m.items[key]
	if ok {
		m.totalKeyAccesses++
	}
	return value, ok
}

func (m *NMap[K, V]) Set(key K, value V) {
	m.Lock()
	defer m.Unlock()

	if _, exists := m.items[key]; !exists {
		m.newKeyInsertions++
	}

	m.items[key] = value
}

func (m *NMap[K, V]) TotalKeyAccessesCount() uint64 {
	m.Lock()
	defer m.Unlock()

	return m.totalKeyAccesses
}

func (m *NMap[K, V]) NewKeyInsertionsCount() uint64 {
	m.Lock()
	defer m.Unlock()

	return m.newKeyInsertions
}
