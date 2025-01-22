// Package limiter provides rate limiting functionality with object pooling.
package limiter

import (
	"sync"

	"concurrent-rate-limiter/internal/algorithms"
)

type AlgorithmType int

const (
	TokenBucket AlgorithmType = iota
	LeakyBucket
)

type limiterPool struct {
	tokenBucketPool *sync.Pool
	leakyBucketPool *sync.Pool
}

var pools = &limiterPool{
	tokenBucketPool: &sync.Pool{
		New: func() interface{} {
			return &algorithms.TokenBucket{}
		},
	},
	leakyBucketPool: &sync.Pool{
		New: func() interface{} {
			return &algorithms.LeakyBucket{}
		},
	},
}

func getTokenBucket() *algorithms.TokenBucket {
	return pools.tokenBucketPool.Get().(*algorithms.TokenBucket)
}

func putTokenBucket(tb *algorithms.TokenBucket) {
	tb.Reset()
	pools.tokenBucketPool.Put(tb)
}

func getLeakyBucket() *algorithms.LeakyBucket {
	return pools.leakyBucketPool.Get().(*algorithms.LeakyBucket)
}

func putLeakyBucket(lb *algorithms.LeakyBucket) {
	lb.Reset()
	pools.leakyBucketPool.Put(lb)
}