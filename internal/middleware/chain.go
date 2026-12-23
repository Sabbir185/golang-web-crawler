package middleware

import (
	"net/http"

	"github.com/Sabbir185/crawling/config"
)

func Apply(app config.App, mux *http.ServeMux) http.Handler {
	limits := BodyLimits{
		Default:   app.MaxBodySize,
		Multipart: app.MaxMultipartSize,
	}

	var handler http.Handler = TrackRoute(mux)
	handler = LimitBody(limits, handler)
	handler = Recover(handler)
	handler = CORS(ParseOrigins(app.CORSAllowedOrigins), handler)
	handler = AccessLog(handler)
	handler = SecurityHeaders(app.Production(), handler)
	return RequestId(handler)
}

