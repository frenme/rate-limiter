package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	rateLimiter.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		panic(err)
	}
}