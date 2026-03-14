package apperror

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
)

const (
	CodeInvalidRequest = "INVALID_REQUEST"
	CodeNotFound       = "NOT_FOUND"
	CodeBlacklisted    = "BLACKLISTED"
	CodeInternalError  = "INTERNAL_ERROR"
)

// AppError is the standard error shape returned by all API endpoints.
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func InvalidRequest(message string) *AppError {
	return &AppError{Code: CodeInvalidRequest, Message: message}
}

func NotFound(resource string) *AppError {
	return &AppError{Code: CodeNotFound, Message: fmt.Sprintf("%s not found", resource)}
}

func Blacklisted() *AppError {
	return &AppError{Code: CodeBlacklisted, Message: "Phone number is blacklisted"}
}

func Internal() *AppError {
	return &AppError{Code: CodeInternalError, Message: "An unexpected error occurred"}
}

// FromBindError converts a ShouldBindJSON error into a clean AppError.
// Validation errors are parsed field-by-field; JSON syntax errors return a generic message.
func FromBindError(err error) *AppError {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		return InvalidRequest(formatValidationErrors(ve))
	}
	return InvalidRequest("Invalid request body")
}

func formatValidationErrors(ve validator.ValidationErrors) string {
	msgs := make([]string, 0, len(ve))
	for _, fe := range ve {
		msgs = append(msgs, validationMessage(fe))
	}
	return strings.Join(msgs, "; ")
}

func validationMessage(fe validator.FieldError) string {
	field := toSnakeCase(fe.Field())
	switch fe.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "min":
		return fmt.Sprintf("%s must have at least %s item(s)", field, fe.Param())
	case "max":
		return fmt.Sprintf("%s must have at most %s item(s)", field, fe.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "e164":
		return fmt.Sprintf("%s must be a valid phone number", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// toSnakeCase converts CamelCase field names (from Go structs) to snake_case for clean API messages.
func toSnakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
