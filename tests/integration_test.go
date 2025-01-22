package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/api"
	"concurrent-rate-limiter/internal/limiter"
)

func TestFullIntegration(t *testing.T) {
	config := algorithms.BucketConfig{
		Rate:     10,
		Period:   time.Second,
		Capacity: 10,
	}
	
	rl := limiter.NewRateLimiter(config)
	server := api.NewServer(rl)
	mux := server.SetupRoutes()
	
	testServer := httptest.NewServer(mux)
	defer testServer.Close()
	
	setLimitReq := api.SetLimitRequest{
		Key:       "integration-test",
		Algorithm: "token-bucket",
		Rate:      5,
		Period:    "1s",
		Capacity:  5,
	}
	
	if err := makeSetLimitRequest(testServer.URL, setLimitReq); err != nil {
		t.Fatalf("Failed to set limit: %v", err)
	}
	
	for i := 0; i < 5; i++ {
		allowed, err := makeCheckRequest(testServer.URL, "integration-test", "token-bucket")
		if err != nil {
			t.Fatalf("Failed to check limit: %v", err)
		}
		if !allowed {
			t.Errorf("Expected request %d to be allowed", i+1)
		}
	}
	
	allowed, err := makeCheckRequest(testServer.URL, "integration-test", "token-bucket")
	if err != nil {
		t.Fatalf("Failed to check limit: %v", err)
	}
	if allowed {
		t.Error("Expected request 6 to be rejected")
	}
	
	if err := makeResetRequest(testServer.URL, "integration-test"); err != nil {
		t.Fatalf("Failed to reset: %v", err)
	}
	
	allowed, err = makeCheckRequest(testServer.URL, "integration-test", "token-bucket")
	if err != nil {
		t.Fatalf("Failed to check limit after reset: %v", err)
	}
	if !allowed {
		t.Error("Expected request after reset to be allowed")
	}
}

func makeSetLimitRequest(baseURL string, req api.SetLimitRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}
	
	resp, err := http.Post(baseURL+"/set-limit", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	return nil
}

func makeCheckRequest(baseURL string, key, algorithm string) (bool, error) {
	req := api.CheckRequest{
		Key:       key,
		Algorithm: algorithm,
	}
	
	jsonData, err := json.Marshal(req)
	if err != nil {
		return false, err
	}
	
	resp, err := http.Post(baseURL+"/check", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	var response api.Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false, err
	}
	
	return response.Allowed, nil
}

func makeResetRequest(baseURL string, key string) error {
	req, err := http.NewRequest("POST", baseURL+"/reset?key="+key, nil)
	if err != nil {
		return err
	}
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	
	return nil
}