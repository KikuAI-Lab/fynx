package api

import (
	"sync"
	"time"
)

// UsageTracker tracks API usage per key.
type UsageTracker struct {
	mu    sync.RWMutex
	usage map[string]*Usage
}

// Usage contains usage statistics for a key.
type Usage struct {
	Requests         int       `json:"requests"`
	TextsClassified  int       `json:"texts_classified"`
	Period           string    `json:"period"`
	LastRequest      time.Time `json:"last_request"`
}

// NewUsageTracker creates a new usage tracker.
func NewUsageTracker() *UsageTracker {
	return &UsageTracker{
		usage: make(map[string]*Usage),
	}
}

// Track tracks a request for the given key.
func (t *UsageTracker) Track(key string, textsCount int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	period := time.Now().Format("2006-01")
	
	u, ok := t.usage[key]
	if !ok || u.Period != period {
		u = &Usage{Period: period}
		t.usage[key] = u
	}

	u.Requests++
	u.TextsClassified += textsCount
	u.LastRequest = time.Now()
}

// Get returns usage for a key.
func (t *UsageTracker) Get(key string) *Usage {
	t.mu.RLock()
	defer t.mu.RUnlock()

	period := time.Now().Format("2006-01")
	
	u, ok := t.usage[key]
	if !ok || u.Period != period {
		return &Usage{Period: period}
	}
	return u
}

// Reset resets usage for a key.
func (t *UsageTracker) Reset(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.usage, key)
}

// All returns all usage data.
func (t *UsageTracker) All() map[string]*Usage {
	t.mu.RLock()
	defer t.mu.RUnlock()

	result := make(map[string]*Usage, len(t.usage))
	for k, v := range t.usage {
		result[k] = v
	}
	return result
}
