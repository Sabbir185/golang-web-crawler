package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
)

type AppError struct {
	StatusCode int
	Code       Code
	Message    string
	Detail     any
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(statusCode int, code Code, message string, detail any) *AppError {
	return &AppError{StatusCode: statusCode, Code: code, Message: message, Detail: detail}
}

func SendAppError(w http.ResponseWriter, r *http.Request, err error) {
	var appError *AppError
	if errors.As(err, &appError) {
		SendError(w, appError.StatusCode, appError.Code, appError.Message, appError.Detail)
		return
	}
	if !errors.Is(err, context.Canceled) {
		slog.ErrorContext(r.Context(), "request failed", "route", r.Pattern, "error", err)
	}
	SendError(w, http.StatusInternalServerError, CodeInternalError, "Internal server error", nil)
}
