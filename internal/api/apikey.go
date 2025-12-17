package api

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// APIKeyInfo contains information about an API key.
type APIKeyInfo struct {
	Key          string    `json:"key"`
	Name         string    `json:"name"`
	Tier         string    `json:"tier"` // free, basic, pro, enterprise
	RateLimit    int       `json:"rate_limit"`
	MonthlyLimit int       `json:"monthly_limit"`
	CreatedAt    time.Time `json:"created_at"`
	ExpiresAt    *time.Time `json:"expires_at,omitempty"`
	Enabled      bool      `json:"enabled"`
}

// Tier presets
var TierPresets = map[string]struct {
	RateLimit    int
	MonthlyLimit int
}{
	"free":       {RateLimit: 10, MonthlyLimit: 1000},
	"basic":      {RateLimit: 100, MonthlyLimit: 10000},
	"pro":        {RateLimit: 1000, MonthlyLimit: 100000},
	"enterprise": {RateLimit: 10000, MonthlyLimit: 1000000},
}

// APIKeyManager manages API keys.
type APIKeyManager struct {
	mu   sync.RWMutex
	keys map[string]*APIKeyInfo
}

// NewAPIKeyManager creates a new API key manager.
func NewAPIKeyManager() *APIKeyManager {
	return &APIKeyManager{
		keys: make(map[string]*APIKeyInfo),
	}
}

// Generate generates a new API key.
func (m *APIKeyManager) Generate(name, tier string) (*APIKeyInfo, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	preset, ok := TierPresets[tier]
	if !ok {
		preset = TierPresets["free"]
		tier = "free"
	}

	info := &APIKeyInfo{
		Key:          "fynx_" + hex.EncodeToString(key),
		Name:         name,
		Tier:         tier,
		RateLimit:    preset.RateLimit,
		MonthlyLimit: preset.MonthlyLimit,
		CreatedAt:    time.Now(),
		Enabled:      true,
	}

	m.mu.Lock()
	m.keys[info.Key] = info
	m.mu.Unlock()

	return info, nil
}

// Add adds an existing API key.
func (m *APIKeyManager) Add(info *APIKeyInfo) {
	m.mu.Lock()
	m.keys[info.Key] = info
	m.mu.Unlock()
}

// AddSimple adds a simple API key with default settings.
func (m *APIKeyManager) AddSimple(key string) {
	preset := TierPresets["basic"]
	m.Add(&APIKeyInfo{
		Key:          key,
		Name:         "default",
		Tier:         "basic",
		RateLimit:    preset.RateLimit,
		MonthlyLimit: preset.MonthlyLimit,
		CreatedAt:    time.Now(),
		Enabled:      true,
	})
}

// Validate validates an API key and returns its info.
func (m *APIKeyManager) Validate(key string) (*APIKeyInfo, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	info, ok := m.keys[key]
	if !ok {
		return nil, false
	}

	if !info.Enabled {
		return nil, false
	}

	if info.ExpiresAt != nil && time.Now().After(*info.ExpiresAt) {
		return nil, false
	}

	return info, true
}

// Remove removes an API key.
func (m *APIKeyManager) Remove(key string) {
	m.mu.Lock()
	delete(m.keys, key)
	m.mu.Unlock()
}

// List returns all API keys.
func (m *APIKeyManager) List() []*APIKeyInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()

	list := make([]*APIKeyInfo, 0, len(m.keys))
	for _, info := range m.keys {
		list = append(list, info)
	}
	return list
}

// Count returns the number of API keys.
func (m *APIKeyManager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.keys)
}
