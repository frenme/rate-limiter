// Package algorithms provides rate limiting algorithms implementations.
package algorithms

import "time"

type LimiterAlgorithm interface {
	Allow() bool
	Reset()
	SetRate(rate int, period time.Duration)
}

type BucketConfig struct {
	Rate     int
	Period   time.Duration
	Capacity int
}