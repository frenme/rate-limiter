// Package api provides HTTP handlers for rate limiter management.
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"concurrent-rate-limiter/internal/algorithms"
	"concurrent-rate-limiter/internal/limiter"
)

type Server struct {
	rateLimiter *limiter.RateLimiter
}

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

func NewServer(rateLimiter *limiter.RateLimiter) *Server {
	return &Server{rateLimiter: rateLimiter}
}

func (s *Server) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/check", s.handleCheck)
	mux.HandleFunc("/set-limit", s.handleSetLimit)
	mux.HandleFunc("/reset", s.handleReset)
	mux.HandleFunc("/remove", s.handleRemove)

	return mux
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		s.sendErrorResponse(w, "Key parameter is required", http.StatusBadRequest)
		return
	}

	s.rateLimiter.Reset(key)

	response := Response{
		Success: true,
		Message: "Limiter reset successfully",
	}

	s.sendJSONResponse(w, response)
}

func (s *Server) handleRemove(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		s.sendErrorResponse(w, "Key parameter is required", http.StatusBadRequest)
		return
	}

	s.rateLimiter.Remove(key)

	response := Response{
		Success: true,
		Message: "Limiter removed successfully",
	}

	s.sendJSONResponse(w, response)
}

func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	algType := s.parseAlgorithmType(req.Algorithm)
	allowed := s.rateLimiter.Allow(req.Key, algType)

	response := Response{
		Success: true,
		Allowed: allowed,
	}

	s.sendJSONResponse(w, response)
}

func (s *Server) handleSetLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SetLimitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	period, err := time.ParseDuration(req.Period)
	if err != nil {
		s.sendErrorResponse(w, "Invalid period format", http.StatusBadRequest)
		return
	}

	config := algorithms.BucketConfig{
		Rate:     req.Rate,
		Period:   period,
		Capacity: req.Capacity,
	}

	algType := s.parseAlgorithmType(req.Algorithm)
	s.rateLimiter.SetLimit(req.Key, algType, config)

	response := Response{
		Success: true,
		Message: "Limit set successfully",
	}

	s.sendJSONResponse(w, response)
}

func (s *Server) parseAlgorithmType(algorithm string) limiter.AlgorithmType {
	switch algorithm {
	case "leaky-bucket":
		return limiter.LeakyBucket
	default:
		return limiter.TokenBucket
	}
}

func (s *Server) sendJSONResponse(w http.ResponseWriter, response Response) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) sendErrorResponse(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := Response{
		Success: false,
		Message: message,
	}

	json.NewEncoder(w).Encode(response)
}
