package algorithms

import (
	"sync"
	"testing"
	"time"
)

func TestLeakyBucket_Allow(t *testing.T) {
	config := BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	lb := NewLeakyBucket(config)
	
	for i := 0; i < 10; i++ {
		if !lb.Allow() {
			t.Errorf("Expected request %d to be allowed", i+1)
		}
	}
	
	if lb.Allow() {
		t.Error("Expected request 11 to be rejected")
	}
}

func TestLeakyBucket_Leak(t *testing.T) {
	config := BucketConfig{
		Rate:     2,
		Period:   time.Second,
		Capacity: 5,
	}
	
	lb := NewLeakyBucket(config)
	
	for i := 0; i < 5; i++ {
		if !lb.Allow() {
			t.Errorf("Expected initial request %d to be allowed", i+1)
		}
	}
	
	if lb.Allow() {
		t.Error("Expected request after capacity to be rejected")
	}
	
	time.Sleep(time.Second + 100*time.Millisecond)
	
	for i := 0; i < 2; i++ {
		if !lb.Allow() {
			t.Errorf("Expected leaked request %d to be allowed", i+1)
		}
	}
	
	if lb.Allow() {
		t.Error("Expected request after leak to be rejected")
	}
}

func TestLeakyBucket_Concurrent(t *testing.T) {
	config := BucketConfig{
		Rate:     100,
		Period:   time.Second,
		Capacity: 100,
	}
	
	lb := NewLeakyBucket(config)
	
	var wg sync.WaitGroup
	totalAllowed := int64(0)
	mu := sync.Mutex{}
	
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			count := 0
			for j := 0; j < 20; j++ {
				if lb.Allow() {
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