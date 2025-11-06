package handlers

import (
	"net/http"

	"github.com/ir1keren/restful-api/pkg/logging"
)

// DataHandler handles protected data endpoints
type DataHandler struct {
	logger *logging.Logger
}

// NewDataHandler creates a new data handler
func NewDataHandler(logger *logging.Logger) *DataHandler {
	return &DataHandler{
		logger: logger,
	}
}

// GetMetrics returns sample metrics data (demo endpoint)
func (h *DataHandler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	// This is a demo endpoint to show protected resource access
	metrics := map[string]interface{}{
		"requests": map[string]interface{}{
			"total":   12345,
			"success": 12000,
			"errors":  345,
		},
		"users": map[string]interface{}{
			"total":  100,
			"active": 85,
		},
		"performance": map[string]interface{}{
			"avg_response_time": "45ms",
			"uptime":            "99.9%",
		},
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"metrics": metrics,
		"message": "Sample protected endpoint - accessed successfully",
	})
}
