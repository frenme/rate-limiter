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

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	httpServer.ListenAndServe()
}