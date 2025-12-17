package api

import (
	"sync"
	"time"
)

// RateLimiter provides rate limiting per API key.
type RateLimiter struct {
	mu           sync.Mutex
	buckets      map[string]*tokenBucket
	defaultLimit int
	window       time.Duration
}

type tokenBucket struct {
	tokens    int
	lastReset time.Time
	limit     int
}

// NewRateLimiter creates a new rate limiter.
func NewRateLimiter(defaultLimit int) *RateLimiter {
	return &RateLimiter{
		buckets:      make(map[string]*tokenBucket),
		defaultLimit: defaultLimit,
		window:       time.Minute,
	}
}

// Allow checks if a request is allowed for the given key.
func (r *RateLimiter) Allow(key string, limit int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if limit == 0 {
		limit = r.defaultLimit
	}

	bucket, ok := r.buckets[key]
	if !ok {
		bucket = &tokenBucket{
			tokens:    limit,
			lastReset: time.Now(),
			limit:     limit,
		}
		r.buckets[key] = bucket
	}

	// Reset if window passed
	if time.Since(bucket.lastReset) >= r.window {
		bucket.tokens = limit
		bucket.lastReset = time.Now()
		bucket.limit = limit
	}

	if bucket.tokens <= 0 {
		return false
	}

	bucket.tokens--
	return true
}

// Remaining returns the number of remaining requests.
func (r *RateLimiter) Remaining(key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	bucket, ok := r.buckets[key]
	if !ok {
		return r.defaultLimit
	}

	// Reset if window passed
	if time.Since(bucket.lastReset) >= r.window {
		return bucket.limit
	}

	return bucket.tokens
}

// Reset resets the rate limit for a key.
func (r *RateLimiter) Reset(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.buckets, key)
}

// Cleanup removes expired buckets.
func (r *RateLimiter) Cleanup() {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := time.Now().Add(-r.window * 2)
	for key, bucket := range r.buckets {
		if bucket.lastReset.Before(cutoff) {
			delete(r.buckets, key)
		}
	}
}
