package middleware

import (
	"net/http"

	"github.com/Sabbir185/crawling/config"
)

func Apply(app config.App, mux *http.ServeMux) http.Handler {
	global := Chain(
		RequestId,
		SecurityHeaders(app.Production()),
		AccessLog,
		CORS(app.CORSAllowedOrigins),
		Recover,
		LimitBody(app.MaxBodySize),
	)
	return global(mux)
}
