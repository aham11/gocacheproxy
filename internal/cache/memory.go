package cache

import (
	"sync"
)

type Memory struct {
	//	mu    sync.RWMutex
	//	store map[string][]byte
	store sync.Map
}

func NewMemory() *Memory {
	return &Memory{
		//		store: make(map[string][]byte),
	}
}

func (m *Memory) Get(key string) ([]byte, bool) {
	//	m.mu.RLock()
	//	defer m.mu.RUnlock()

	value, ok := m.store.Load(key)
	if !ok {
		return nil, false
	}
	body, ok := value.([]byte)
	if !ok {
		return nil, false
	}
	return body, true
}
func (m *Memory) Set(key string, value []byte) {
	//	m.mu.Lock()
	//	defer m.mu.Unlock()
	m.store.Store(key, value)
}
