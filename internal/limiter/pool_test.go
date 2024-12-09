package limiter

import (
	"sync"
	"testing"

	"concurrent-rate-limiter/internal/algorithms"
)

func TestTokenBucketPool(t *testing.T) {
	tb1 := getTokenBucket()
	tb2 := getTokenBucket()
	
	if tb1 == nil || tb2 == nil {
		t.Error("Expected non-nil token buckets from pool")
	}
	
	putTokenBucket(tb1)
	putTokenBucket(tb2)
	
	tb3 := getTokenBucket()
	tb4 := getTokenBucket()
	
	if tb3 == nil || tb4 == nil {
		t.Error("Expected non-nil token buckets from pool after return")
	}
}

func TestLeakyBucketPool(t *testing.T) {
	lb1 := getLeakyBucket()
	lb2 := getLeakyBucket()
	
	if lb1 == nil || lb2 == nil {
		t.Error("Expected non-nil leaky buckets from pool")
	}
	
	putLeakyBucket(lb1)
	putLeakyBucket(lb2)
	
	lb3 := getLeakyBucket()
	lb4 := getLeakyBucket()
	
	if lb3 == nil || lb4 == nil {
		t.Error("Expected non-nil leaky buckets from pool after return")
	}
}

func TestPoolConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			
			tb := getTokenBucket()
			if tb == nil {
				t.Error("Expected non-nil token bucket from pool")
				return
			}
			
			lb := getLeakyBucket()
			if lb == nil {
				t.Error("Expected non-nil leaky bucket from pool")
				return
			}
			
			putTokenBucket(tb)
			putLeakyBucket(lb)
		}()
	}
	
	wg.Wait()
}