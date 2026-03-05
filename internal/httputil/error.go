package httputil

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type APIError struct {
	StatusCode int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s:  %s", e.Code, e.Message)
}

func SendError(w http.ResponseWriter, apiErr *APIError) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(apiErr.StatusCode)
	json.NewEncoder(w).Encode(apiErr)
}

func NewBadRequestError(message string) *APIError {
	return &APIError{
		StatusCode: 400,
		Code:       "BAD_REQUEST",
		Message:    message,
	}
}

func NewNotFoundError(message string) *APIError {
	return &APIError{
		StatusCode: 404,
		Code:       "NOT_FOUND",
		Message:    message,
	}
}

func NewInternalServerError(message string) *APIError {
	return &APIError{
		StatusCode: 500,
		Code:       "INTERNAL_SERVER_ERROR",
		Message:    message,
	}
}
