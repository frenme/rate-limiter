package limiter

import (
	"sync"
	"testing"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
)

func TestRateLimiter_Allow(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key := "test-key"
	
	for i := 0; i < 10; i++ {
		if !rl.Allow(key, TokenBucket) {
			t.Errorf("Expected request %d to be allowed", i+1)
		}
	}
	
	if rl.Allow(key, TokenBucket) {
		t.Error("Expected request 11 to be rejected")
	}
}

func TestRateLimiter_MultipleKeys(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     5,
		Period:   time.Second,
		Capacity: 5,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key1 := "user1"
	key2 := "user2"
	
	for i := 0; i < 5; i++ {
		if !rl.Allow(key1, TokenBucket) {
			t.Errorf("Expected request %d for key1 to be allowed", i+1)
		}
		if !rl.Allow(key2, TokenBucket) {
			t.Errorf("Expected request %d for key2 to be allowed", i+1)
		}
	}
	
	if rl.Allow(key1, TokenBucket) {
		t.Error("Expected request 6 for key1 to be rejected")
	}
	if rl.Allow(key2, TokenBucket) {
		t.Error("Expected request 6 for key2 to be rejected")
	}
}

func TestRateLimiter_SetLimit(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     5,
		Period:   time.Second,
		Capacity: 5,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key := "test-key"
	
	newConfig := algorithms.BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	rl.SetLimit(key, TokenBucket, newConfig)
	
	allowedCount := 0
	for i := 0; i < 15; i++ {
		if rl.Allow(key, TokenBucket) {
			allowedCount++
		}
	}
	
	if allowedCount != 10 {
		t.Errorf("Expected 10 requests to be allowed with new limit, got %d", allowedCount)
	}
}

func TestRateLimiter_Reset(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     5,
		Period:   time.Second,
		Capacity: 5,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key := "test-key"
	
	for i := 0; i < 5; i++ {
		rl.Allow(key, TokenBucket)
	}
	
	if rl.Allow(key, TokenBucket) {
		t.Error("Expected request after capacity to be rejected")
	}
	
	rl.Reset(key)
	
	if !rl.Allow(key, TokenBucket) {
		t.Error("Expected request after reset to be allowed")
	}
}

func TestRateLimiter_Remove(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     5,
		Period:   time.Second,
		Capacity: 5,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key := "test-key"
	
	rl.Allow(key, TokenBucket)
	rl.Remove(key)
	
	for i := 0; i < 5; i++ {
		if !rl.Allow(key, TokenBucket) {
			t.Errorf("Expected request %d after remove to be allowed", i+1)
		}
	}
}

func TestRateLimiter_Concurrent(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     100,
		Period:   time.Second,
		Capacity: 100,
	}
	
	rl := NewRateLimiter(config)
	defer rl.Stop()
	
	key := "test-key"
	var wg sync.WaitGroup
	totalAllowed := int64(0)
	mu := sync.Mutex{}
	
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := 0
			for j := 0; j < 20; j++ {
				if rl.Allow(key, TokenBucket) {
					count++
				}
			}
			mu.Lock()
			totalAllowed += int64(count)
			mu.Unlock()
		}()
	}
	
	wg.Wait()
	
	if totalAllowed != 100 {
		t.Errorf("Expected exactly 100 requests to be allowed, got %d", totalAllowed)
	}
}