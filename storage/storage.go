package storage

import "sync"

type MemoryStore struct {
	mu   sync.RWMutex
	data map[string]string
}

type Store interface {
	Save(short, long string)
	Get(short string) (string, bool)
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make(map[string]string),
	}
}

var StoreInstance = NewMemoryStore()

func (s *MemoryStore) Save(short, long string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[short] = long
}
func (s *MemoryStore) Get(short string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.data[short]
	return val, ok
}
