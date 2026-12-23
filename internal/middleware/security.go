package middleware

import (
	"mime"
	"net/http"

	"github.com/Sabbir185/crawling/pkg/httpx"
)

const (
	apiContentSecurityPolicy = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	strictTransportSecurity  = "max-age=63072000; includeSubDomains"
)

func SecurityHeaders(production bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("Content-Security-Policy", apiContentSecurityPolicy)
		header.Set("Cross-Origin-Opener-Policy", "same-origin")
		if production {
			header.Set("Strict-Transport-Security", strictTransportSecurity)
		}
		next.ServeHTTP(w, r)
	})
}

type BodyLimits struct {
	Default   int64
	Multipart int64
}

func LimitBody(limits BodyLimits, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limit := limits.Default
		if mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mediaType == "multipart/form-data" {
			limit = limits.Multipart
		}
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

