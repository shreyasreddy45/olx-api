package httpx

import (
	"encoding/json"
	"net/http"
)

type Code string

const (
	CodeInvalidID       Code = "invalid_id"
	CodeInternalEror    Code = "internal_error"
	CodeMalFormedJSON   Code = "invalid request json body"
	CodeValidationError Code = "validation_error"
)

type errorEnvolpe struct {
	Error errorPayload
}

type errorPayload struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func Error(w http.ResponseWriter, status int, message string, code Code) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvolpe{
		Error: errorPayload{
			Code:    code,
			Message: message,
		},
	})
}

func ValidateError(w http.ResponseWriter, status int, message string, code Code, field string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorEnvolpe{
		Error: errorPayload{
			Code:    code,
			Message: message,
			Field:   field,
		},
	})
}
