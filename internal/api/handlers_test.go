package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/limiter"
)

func TestServer_HandleCheck(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	rl := limiter.NewRateLimiter(config)
	server := NewServer(rl)
	
	req := CheckRequest{
		Key:       "test-key",
		Algorithm: "token-bucket",
	}
	
	jsonData, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/check", bytes.NewBuffer(jsonData))
	httpReq.Header.Set("Content-Type", "application/json")
	
	recorder := httptest.NewRecorder()
	server.handleCheck(recorder, httpReq)
	
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
	
	var response Response
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	
	if !response.Success {
		t.Error("Expected success to be true")
	}
	
	if !response.Allowed {
		t.Error("Expected first request to be allowed")
	}
}

func TestServer_HandleSetLimit(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     5,
		Period:   time.Second,
		Capacity: 5,
	}
	
	rl := limiter.NewRateLimiter(config)
	server := NewServer(rl)
	
	req := SetLimitRequest{
		Key:       "test-key",
		Algorithm: "token-bucket",
		Rate:      20,
		Period:    "1s",
		Capacity:  20,
	}
	
	jsonData, _ := json.Marshal(req)
	httpReq := httptest.NewRequest("POST", "/set-limit", bytes.NewBuffer(jsonData))
	httpReq.Header.Set("Content-Type", "application/json")
	
	recorder := httptest.NewRecorder()
	server.handleSetLimit(recorder, httpReq)
	
	if recorder.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", recorder.Code)
	}
	
	var response Response
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	
	if !response.Success {
		t.Error("Expected success to be true")
	}
}