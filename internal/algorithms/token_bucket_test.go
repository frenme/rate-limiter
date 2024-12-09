package algorithms

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucket_Allow(t *testing.T) {
	config := BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	tb := NewTokenBucket(config)
	
	for i := 0; i < 10; i++ {
		if !tb.Allow() {
			t.Errorf("Expected request %d to be allowed", i+1)
		}
	}
	
	if tb.Allow() {
		t.Error("Expected request 11 to be rejected")
	}
}

func TestTokenBucket_Refill(t *testing.T) {
	config := BucketConfig{
		Rate:     2,
		Period:   time.Second,
		Capacity: 5,
	}
	
	tb := NewTokenBucket(config)
	
	for i := 0; i < 5; i++ {
		if !tb.Allow() {
			t.Errorf("Expected initial request %d to be allowed", i+1)
		}
	}
	
	if tb.Allow() {
		t.Error("Expected request after capacity to be rejected")
	}
	
	time.Sleep(time.Second + 100*time.Millisecond)
	
	for i := 0; i < 2; i++ {
		if !tb.Allow() {
			t.Errorf("Expected refilled request %d to be allowed", i+1)
		}
	}
	
	if tb.Allow() {
		t.Error("Expected request after refill to be rejected")
	}
}

func TestTokenBucket_Concurrent(t *testing.T) {
	config := BucketConfig{
		Rate:     100,
		Period:   time.Second,
		Capacity: 100,
	}
	
	tb := NewTokenBucket(config)
	
	var wg sync.WaitGroup
	totalAllowed := int64(0)
	mu := sync.Mutex{}
	
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := 0
			for j := 0; j < 20; j++ {
				if tb.Allow() {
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