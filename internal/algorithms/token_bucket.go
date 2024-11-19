package algorithms

import (
	"sync"
	"time"
)

type TokenBucket struct {
	mu         sync.Mutex
	tokens     int
	capacity   int
	rate       int
	period     time.Duration
	lastUpdate time.Time
}

func NewTokenBucket(config BucketConfig) *TokenBucket {
	return &TokenBucket{
		tokens:     config.Capacity,
		capacity:   config.Capacity,
		rate:       config.Rate,
		period:     config.Period,
		lastUpdate: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastUpdate)

	if elapsed >= tb.period {
		tokensToAdd := int(elapsed / tb.period * time.Duration(tb.rate))
		tb.tokens += tokensToAdd
		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}
		tb.lastUpdate = now
	}

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}

func (tb *TokenBucket) Reset() {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.tokens = tb.capacity
	tb.lastUpdate = time.Now()
}

func (tb *TokenBucket) SetRate(rate int, period time.Duration) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.rate = rate
	tb.period = period
	tb.lastUpdate = time.Now()
}
