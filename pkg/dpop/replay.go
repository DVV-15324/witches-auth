package dpop

import (
	"context"
	"sync"
	"time"
)

type memoryReplayCache struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

func NewMemoryReplayCache() ReplayCache {
	return &memoryReplayCache{seen: make(map[string]time.Time)}
}

func (m *memoryReplayCache) Seen(_ context.Context, jti string, ttl time.Duration) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	// lazy cleanup
	for k, exp := range m.seen {
		if now.After(exp) {
			delete(m.seen, k)
		}
	}
	if exp, ok := m.seen[jti]; ok && now.Before(exp) {
		return true, nil
	}
	m.seen[jti] = now.Add(ttl)
	return false, nil
}
