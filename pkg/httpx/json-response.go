package httpx

import (
	"encoding/json"
	"net/http"
)

type Status string

const (
	StatusSuccess Status = "success"
	StatusError   Status = "error"
)

type Code string

const (
	CodeDataFetch       Code = "data_fetched"
	CodeDataCreated     Code = "data_created"
	CodeDataUpdated     Code = "data_updated"
	CodeInvalidRequest  Code = "invalid_request"
	CodeValidationError Code = "validation_error"
	CodeInternalError   Code = "internal_server_error"
	CodeNotFound        Code = "not_found"
	CodeConflict        Code = "conflict"
	CodeRateLimited     Code = "rate_limited"
	CodeLimitExceeded   Code = "limit_exceeded"
	CodeFileTooLarge    Code = "file_too_large"
)

type JsonResponse struct {
	Status  Status `json:"status"`
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, statusCode int, resp *JsonResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(resp)
}

func SendSuccess(w http.ResponseWriter, statusCode int, code Code, message string, values ...any) {
	var data any
	if len(values) > 0 {
		data = values[0]
	}
	writeJSON(w, statusCode, &JsonResponse{
		Status:  StatusSuccess,
		Code:    code,
		Message: message,
		Data:    data,
	})
}

func SendError(w http.ResponseWriter, statusCode int, code Code, message string, err any) {
	writeJSON(w, statusCode, &JsonResponse{
		Status:  StatusError,
		Code:    code,
		Message: message,
		Error:   err,
	})
}
