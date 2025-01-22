package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/limiter"
)

func TestRateLimitMiddleware_Allow(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	rl := limiter.NewRateLimiter(config)
	middleware := RateLimitMiddleware(rl)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	wrappedHandler := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	recorder := httptest.NewRecorder()
	
	wrappedHandler.ServeHTTP(recorder, req)
	
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
	
	if recorder.Body.String() != "success" {
		t.Errorf("Expected 'success', got %s", recorder.Body.String())
	}
}

func TestRateLimitMiddleware_Reject(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     2,
		Period:   time.Second,
		Capacity: 2,
	}
	
	rl := limiter.NewRateLimiter(config)
	middleware := RateLimitMiddleware(rl)
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	wrappedHandler := middleware(handler)
	
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	
	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		wrappedHandler.ServeHTTP(recorder, req)
		
		if recorder.Code != http.StatusOK {
			t.Errorf("Expected status 200 for request %d, got %d", i+1, recorder.Code)
		}
	}
	
	recorder := httptest.NewRecorder()
	wrappedHandler.ServeHTTP(recorder, req)
	
	if recorder.Code != http.StatusTooManyRequests {
		t.Errorf("Expected status 429, got %d", recorder.Code)
	}
}

func TestGetClientIP_XForwardedFor(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.1")
	req.RemoteAddr = "192.168.1.1:8080"
	
	ip := getClientIP(req)
	
	if ip != "203.0.113.1" {
		t.Errorf("Expected IP 203.0.113.1, got %s", ip)
	}
}

func TestGetClientIP_XRealIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Real-IP", "203.0.113.1")
	req.RemoteAddr = "192.168.1.1:8080"
	
	ip := getClientIP(req)
	
	if ip != "203.0.113.1" {
		t.Errorf("Expected IP 203.0.113.1, got %s", ip)
	}
}

func TestGetClientIP_RemoteAddr(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)
	req.RemoteAddr = "192.168.1.1:8080"
	
	ip := getClientIP(req)
	
	if ip != "192.168.1.1:8080" {
		t.Errorf("Expected IP 192.168.1.1:8080, got %s", ip)
	}
}