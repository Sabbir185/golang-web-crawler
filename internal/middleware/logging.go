package middleware

import (
	"cmp"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &responseRecorder{ResponseWriter: w}

		defer func() {
			route := r.URL.Path
			if _, path, found := strings.Cut(r.Pattern, " "); found {
				route = path
			}
			slog.Info("http request",
				"request_id", RequestIdFromContext(r.Context()),
				"method", r.Method,
				"route", route,
				"status", cmp.Or(rec.status, http.StatusOK),
				"duration_ms", time.Since(start).Milliseconds(),
			)
		}()

		next.ServeHTTP(rec, r)
	})
}
