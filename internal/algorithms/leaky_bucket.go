package algorithms

import (
	"sync"
	"time"
)

type LeakyBucket struct {
	mu           sync.Mutex
	requests     int
	capacity     int
	leakRate     int
	leakPeriod   time.Duration
	lastLeak     time.Time
}

func NewLeakyBucket(config BucketConfig) *LeakyBucket {
	return &LeakyBucket{
		requests:   0,
		capacity:   config.Capacity,
		leakRate:   config.Rate,
		leakPeriod: config.Period,
		lastLeak:   time.Now(),
	}
}

func (lb *LeakyBucket) Allow() bool {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(lb.lastLeak)
	
	if elapsed >= lb.leakPeriod {
		leaks := int(elapsed / lb.leakPeriod * time.Duration(lb.leakRate))
		lb.requests -= leaks
		if lb.requests < 0 {
			lb.requests = 0
		}
		lb.lastLeak = now
	}

	if lb.requests < lb.capacity {
		lb.requests++
		return true
	}
	return false
}

func (lb *LeakyBucket) Reset() {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.requests = 0
	lb.lastLeak = time.Now()
}

func (lb *LeakyBucket) SetRate(rate int, period time.Duration) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.leakRate = rate
	lb.leakPeriod = period
	lb.lastLeak = time.Now()
}