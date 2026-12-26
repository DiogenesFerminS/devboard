package handler

import (
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"

	"github.com/DiogenesFerminS/devboard/internal/domain"
	"github.com/DiogenesFerminS/devboard/internal/validator"
)

type errorResponse struct {
	Error   string                      `json:"error"`
	Details []validator.ValidationError `json:"details,omitempty"`
}

// ResponseError centalized all exceptions defined in own domain
func ResponseError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var message string
	var status int

	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, domain.ErrAlreadyExists):
		status = http.StatusConflict
		message = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		status = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
		message = err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		status = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, domain.ErrInternal):
		status = http.StatusInternalServerError
		message = err.Error()
	default:
		status = http.StatusInternalServerError
		message = "Error interno del servidor"
		logger.ErrorContext(request.Context(), "Error no clasificado",
			"method", request.Method,
			"path", request.URL.Path,
			"error", err,
		)
	}

	responseJSON(writer, status, errorResponse{Error: message})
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
