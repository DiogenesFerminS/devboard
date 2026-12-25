// Package validator provide a validation functions
package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator must be used for abstract logic of v10 package
type Validator struct {
	validate *validator.Validate
}

// New its a function that we can use for create a new instance of validator
func New() *Validator {
	return &Validator{
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// ValidationError its a struct that provide to us a centralized solution to manage a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validate function allows us to validate any struct or primitive value with v10 tags.
func (v *Validator) Validate(s interface{}) []ValidationError {
	err := v.validate.Struct(s)

	if err == nil {
		return nil
	}

	var errors []ValidationError

	validationError, ok := err.(validator.ValidationErrors)

	if !ok {
		return nil
	}

	for _, e := range validationError {
		errors = append(errors, ValidationError{
			Field:   strings.ToLower(e.Field()),
			Message: translateTag(e),
		})
	}

	return errors
}

func translateTag(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "Este campo es obligatorio"
	case "email":
		return "Debe ser un correo valido"
	case "min":
		return fmt.Sprintf("Debe tener un minimo de %s caracteres", e.Param())
	case "max":
		return fmt.Sprintf("Debe tener un maximo de %s caracteres", e.Param())
	default:
		return "Valor invalido"
	}
}
