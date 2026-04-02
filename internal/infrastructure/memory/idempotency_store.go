package memory

import (
	"context"
	"fmt"
	"sync"
)

type IdempotencyStore struct {
	mu    sync.RWMutex
	items map[string]string
}

func NewIdempotencyStore() *IdempotencyStore {
	return &IdempotencyStore{
		items: make(map[string]string),
	}
}

func (s *IdempotencyStore) Get(_ context.Context, scope, key string) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	value, ok := s.items[compositeKey(scope, key)]
	return value, ok, nil
}

func (s *IdempotencyStore) Save(_ context.Context, scope, key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	composite := compositeKey(scope, key)
	if _, exists := s.items[composite]; !exists {
		s.items[composite] = value
	}
	return nil
}

func compositeKey(scope, key string) string {
	return fmt.Sprintf("%s:%s", scope, key)
}
