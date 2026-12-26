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

type ProblemDetails struct {
	Type     string                      `json:"type"`
	Title    string                      `json:"title"`
	Status   int                         `json:"status"`
	Details  string                      `json:"detail"`
	Instance string                      `json:"instance"`
	Errors   []validator.ValidationError `json:"errors,omitempty"`
}

const problemBaseURL = "http://localhost:3000/api/docs"

// ResponseError centalized all exceptions defined in own domain
func ResponseError(writer http.ResponseWriter, request *http.Request, logger *slog.Logger, err error) {
	var problem ProblemDetails
	problem.Instance = request.URL.Path

	switch {
	case errors.Is(err, domain.ErrNotFound):
		problem.Type = problemBaseURL + "/not-found"
		problem.Title = "Recurso no encontrado"
		problem.Status = http.StatusNotFound
		problem.Details = err.Error()
	case errors.Is(err, domain.ErrAlreadyExists):
		problem.Type = problemBaseURL + "/already-exists"
		problem.Title = "El recurso ya existe"
		problem.Status = http.StatusConflict
		problem.Details = err.Error()
	case errors.Is(err, domain.ErrUnauthorized):
		problem.Type = problemBaseURL + "/unauthorized"
		problem.Title = "Acceso no autorizado"
		problem.Status = http.StatusUnauthorized
		problem.Details = err.Error()
	case errors.Is(err, domain.ErrForbidden):
		problem.Type = problemBaseURL + "/forbidden"
		problem.Title = "Acceso denegado"
		problem.Status = http.StatusForbidden
		problem.Details = err.Error()
	case errors.Is(err, domain.ErrInvalidInput):
		problem.Type = problemBaseURL + "/invalid-input"
		problem.Title = "Input invalido"
		problem.Status = http.StatusBadRequest
		problem.Details = err.Error()
	case errors.Is(err, domain.ErrInternal):
		problem.Type = problemBaseURL + "/internal-server-error"
		problem.Title = "Error interno del servidor"
		problem.Status = http.StatusInternalServerError
		problem.Details = err.Error()
	default:
		problem.Type = problemBaseURL + "/internal-server-error"
		problem.Title = "Ha ocurrido un error inesperado"
		problem.Status = http.StatusInternalServerError
		problem.Details = err.Error()
		logger.ErrorContext(request.Context(), "Error no clasificado",
			"method", request.Method,
			"path", request.URL.Path,
			"error", err,
		)
	}

	writer.Header().Set("Content-Type", "application/problem+json")
	writer.WriteHeader(problem.Status)
	json.NewEncoder(writer).Encode(problem)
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
