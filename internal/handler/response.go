package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/DiogenesFerminS/devboard/internal/validator"
)

type errorResponse struct {
	Error   string                      `json:"error"`
	Details []validator.ValidationError `json:"details,omitempty"`
}

// ResponseJSON it's a wrapper that allow us customized a positive responses
func ResponseJSON(writer http.ResponseWriter, status int, data any) {
	responseJSON(writer, status, data)
}

// ResponseValidationError it's a wrapper that allow us customized a bad responses
func ResponseValidationError(writer http.ResponseWriter, errs []validator.ValidationError) {
	responseJSON(writer, http.StatusBadRequest, errorResponse{
		Error:   "Datos de entrada invalidos",
		Details: errs,
	})
}

func responseJSON(writer http.ResponseWriter, status int, data any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(data); err != nil {
		log.Printf("error encoding JSON response: %v", err)
	}

}
