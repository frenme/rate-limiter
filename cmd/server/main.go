package main

import (
	"net/http"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/api"
	"concurrent-rate-limiter/internal/limiter"
)

func main() {
	defaultConfig := algorithms.BucketConfig{
		Rate:     100,
		Period:   time.Minute,
		Capacity: 100,
	}

	rateLimiter := limiter.NewRateLimiter(defaultConfig)
	
	server := api.NewServer(rateLimiter)
	mux := server.SetupRoutes()
	
	rateLimitedMux := api.RateLimitMiddleware(rateLimiter)(mux)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      rateLimitedMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	httpServer.ListenAndServe()
}