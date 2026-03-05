package httputil

import (
	"encoding/json"
	"net/http"
)

type APIResponse struct {
	StatusCode int    `json:"-"`
	Message    string `json:"message,omitempty"`
	Data       any    `json:"data,omitempty"`
}

func SendResponse(w http.ResponseWriter, apiResp *APIResponse) {
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(apiResp.StatusCode)
	json.NewEncoder(w).Encode(apiResp)
}

func NewOKResponse(message string, data any) *APIResponse {
	return &APIResponse{StatusCode: 200, Message: message, Data: data}
}

func NewCreatedResponse(message string, data any) *APIResponse {
	return &APIResponse{StatusCode: 201, Message: message, Data: data}
}

func NewNoContentResponse(message string, data any) *APIResponse {
	return &APIResponse{StatusCode: 204}
}
