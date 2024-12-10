package benchmarks

import (
	"fmt"
	"testing"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/limiter"
)

func BenchmarkTokenBucket_Allow(b *testing.B) {
	config := algorithms.BucketConfig{
		Rate:     1000000,
		Period:   time.Second,
		Capacity: 1000000,
	}
	
	tb := algorithms.NewTokenBucket(config)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Allow()
		}
	})
}

func BenchmarkRateLimiter_SingleKey(b *testing.B) {
	config := algorithms.BucketConfig{
		Rate:     1000000,
		Period:   time.Second,
		Capacity: 1000000,
	}
	
	rl := limiter.NewRateLimiter(config)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rl.Allow("benchmark-key", limiter.TokenBucket)
		}
	})
}

func BenchmarkRateLimiter_MultipleKeys(b *testing.B) {
	config := algorithms.BucketConfig{
		Rate:     1000000,
		Period:   time.Second,
		Capacity: 1000000,
	}
	
	rl := limiter.NewRateLimiter(config)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key-%d", i%1000)
			rl.Allow(key, limiter.TokenBucket)
			i++
		}
	})
}