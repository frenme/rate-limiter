package limiter

import (
	"sync"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
)

type LimiterEntry struct {
	algorithm algorithms.LimiterAlgorithm
	algType   AlgorithmType
	lastUsed  time.Time
}

type RateLimiter struct {
	limiters     sync.Map
	cleanupMutex sync.Mutex
	defaultConfig algorithms.BucketConfig
	stopCleanup  chan struct{}
}

func NewRateLimiter(defaultConfig algorithms.BucketConfig) *RateLimiter {
	rl := &RateLimiter{
		defaultConfig: defaultConfig,
		stopCleanup:   make(chan struct{}),
	}
	
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) Allow(key string, algType AlgorithmType) bool {
	entry, loaded := rl.limiters.LoadOrStore(key, &LimiterEntry{
		algorithm: rl.createAlgorithm(algType, rl.defaultConfig),
		algType:   algType,
		lastUsed:  time.Now(),
	})

	limiterEntry := entry.(*LimiterEntry)
	limiterEntry.lastUsed = time.Now()
	
	if !loaded {
		return limiterEntry.algorithm.Allow()
	}

	return limiterEntry.algorithm.Allow()
}

func (rl *RateLimiter) SetLimit(key string, algType AlgorithmType, config algorithms.BucketConfig) {
	entry, loaded := rl.limiters.LoadOrStore(key, &LimiterEntry{
		algorithm: rl.createAlgorithm(algType, config),
		algType:   algType,
		lastUsed:  time.Now(),
	})

	if loaded {
		limiterEntry := entry.(*LimiterEntry)
		limiterEntry.algorithm.SetRate(config.Rate, config.Period)
		limiterEntry.lastUsed = time.Now()
	}
}

func (rl *RateLimiter) Reset(key string) {
	if entry, ok := rl.limiters.Load(key); ok {
		limiterEntry := entry.(*LimiterEntry)
		limiterEntry.algorithm.Reset()
		limiterEntry.lastUsed = time.Now()
	}
}

func (rl *RateLimiter) Remove(key string) {
	if entry, ok := rl.limiters.LoadAndDelete(key); ok {
		limiterEntry := entry.(*LimiterEntry)
		rl.returnToPool(limiterEntry)
	}
}

func (rl *RateLimiter) createAlgorithm(algType AlgorithmType, config algorithms.BucketConfig) algorithms.LimiterAlgorithm {
	switch algType {
	case TokenBucket:
		tb := getTokenBucket()
		*tb = *algorithms.NewTokenBucket(config)
		return tb
	case LeakyBucket:
		lb := getLeakyBucket()
		*lb = *algorithms.NewLeakyBucket(config)
		return lb
	default:
		return algorithms.NewTokenBucket(config)
	}
}

func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.cleanupMutex.Lock()
			cutoff := time.Now().Add(-10 * time.Minute)
			
			rl.limiters.Range(func(key, value interface{}) bool {
				entry := value.(*LimiterEntry)
				if entry.lastUsed.Before(cutoff) {
					rl.limiters.Delete(key)
					rl.returnToPool(entry)
				}
				return true
			})
			rl.cleanupMutex.Unlock()
		case <-rl.stopCleanup:
			return
		}
	}
}

func (rl *RateLimiter) Stop() {
	close(rl.stopCleanup)
}

func (rl *RateLimiter) returnToPool(entry *LimiterEntry) {
	switch entry.algType {
	case TokenBucket:
		if tb, ok := entry.algorithm.(*algorithms.TokenBucket); ok {
			putTokenBucket(tb)
		}
	case LeakyBucket:
		if lb, ok := entry.algorithm.(*algorithms.LeakyBucket); ok {
			putLeakyBucket(lb)
		}
	}
}