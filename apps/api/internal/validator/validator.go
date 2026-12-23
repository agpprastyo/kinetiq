package validator

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

type CustomValidator struct {
	validate *validator.Validate
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func New() *CustomValidator {
	return &CustomValidator{
		validate: validator.New(),
	}
}

func (cv *CustomValidator) Validate(i interface{}) []ValidationError {
	err := cv.validate.Struct(i)
	if err == nil {
		return nil
	}

	var valErrs validator.ValidationErrors
	if !errors.As(err, &valErrs) {
		return []ValidationError{{Field: "body", Message: err.Error()}}
	}

	var out []ValidationError
	for _, fieldErr := range valErrs {
		out = append(out, ValidationError{
			Field:   strings.ToLower(fieldErr.Field()),
			Message: formatMessage(fieldErr),
		})
	}
	return out
}

func formatMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", strings.ToLower(err.Field()))
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", strings.ToLower(err.Field()), err.Param())
	case "max":
		return fmt.Sprintf("%s cannot exceed %s characters", strings.ToLower(err.Field()), err.Param())
	default:
		return fmt.Sprintf("%s failed validation on %s", strings.ToLower(err.Field()), err.Tag())
	}
}
