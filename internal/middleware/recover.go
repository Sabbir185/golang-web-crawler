package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/Sabbir185/crawling/pkg/httpx"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &responseRecorder{ResponseWriter: w}

		defer func() {
			err := recover()
			if err == nil {
				return
			}
			if err == http.ErrAbortHandler {
				panic(err)
			}

			slog.Error("panic recovered",
				"request_id", RequestIdFromContext(r.Context()),
				"error", err,
				"stack", string(debug.Stack()),
			)
			if rec.status != 0 {
				panic(http.ErrAbortHandler)
			}
			httpx.SendError(w, http.StatusInternalServerError, httpx.CodeInternalError, "Internal server error", nil)
		}()

		next.ServeHTTP(rec, r)
	})
}
