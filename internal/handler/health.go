// Package handler its a package that provides HTTP handlers for various endpoints in the application.
package handler

import (
	"encoding/json"
	"net/http"
)

// HealthHandler is an HTTP handler that responds to health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a new instance of HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

type healthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// ServeHTTP handles HTTP requests for the health check endpoint and responds with a JSON payload indicating the service's health status.
func (handle *HealthHandler) ServeHTTP(writer http.ResponseWriter, _ *http.Request) {
	resp := healthResponse{
		Status:  "ok",
		Version: "0.0.1",
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(writer).Encode(resp); err != nil {
		return
	}
}
