package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type SetLimitRequest struct {
	Key       string `json:"key"`
	Algorithm string `json:"algorithm"`
	Rate      int    `json:"rate"`
	Period    string `json:"period"`
	Capacity  int    `json:"capacity"`
}

type CheckRequest struct {
	Key       string `json:"key"`
	Algorithm string `json:"algorithm"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Allowed bool   `json:"allowed,omitempty"`
}

func main() {
	baseURL := "http://localhost:8080"

	setLimitReq := SetLimitRequest{
		Key:       "user123",
		Algorithm: "token-bucket",
		Rate:      10,
		Period:    "1m",
		Capacity:  10,
	}

	if err := setLimit(baseURL, setLimitReq); err != nil {
		fmt.Printf("Error setting limit: %v\n", err)
		return
	}

	for i := 0; i < 15; i++ {
		allowed, err := checkLimit(baseURL, "user123", "token-bucket")
		if err != nil {
			fmt.Printf("Error checking limit: %v\n", err)
			continue
		}

		status := "ALLOWED"
		if !allowed {
			status = "REJECTED"
		}
		fmt.Printf("Request %d: %s\n", i+1, status)

		time.Sleep(100 * time.Millisecond)
	}

	if err := resetLimit(baseURL, "user123"); err != nil {
		fmt.Printf("Error resetting limit: %v\n", err)
	}

	fmt.Println("After reset:")
	for i := 0; i < 5; i++ {
		allowed, err := checkLimit(baseURL, "user123", "token-bucket")
		if err != nil {
			fmt.Printf("Error checking limit: %v\n", err)
			continue
		}

		status := "ALLOWED"
		if !allowed {
			status = "REJECTED"
		}
		fmt.Printf("Request %d: %s\n", i+1, status)

		time.Sleep(100 * time.Millisecond)
	}
}

func setLimit(baseURL string, req SetLimitRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return err
	}

	resp, err := http.Post(baseURL+"/set-limit", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return err
	}

	if !response.Success {
		return fmt.Errorf("failed to set limit: %s", response.Message)
	}

	return nil
}

func checkLimit(baseURL string, key, algorithm string) (bool, error) {
	req := CheckRequest{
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

	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return false, err
	}

	return response.Allowed, nil
}

func resetLimit(baseURL string, key string) error {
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

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var response Response
	if err := json.Unmarshal(body, &response); err != nil {
		return err
	}

	if !response.Success {
		return fmt.Errorf("failed to reset: %s", response.Message)
	}

	return nil
}
