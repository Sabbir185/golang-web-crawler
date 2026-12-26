package middleware

import (
	"net/http"

	"github.com/Sabbir185/crawling/pkg/httpx"
)

func LimitBody(limit int64) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > limit {
				httpx.SendError(w, http.StatusRequestEntityTooLarge, httpx.CodeFileTooLarge, "The request body is too large", map[string]int64{"maxSizeBytes": limit})
				return
			}
			if r.Body != nil && r.Body != http.NoBody {
				r.Body = http.MaxBytesReader(w, r.Body, limit)
			}
			next.ServeHTTP(w, r)
		})
	}
}
