package internal

import (
	"net/http"

	"github.com/Sabbir185/crawling/config"
	"github.com/Sabbir185/crawling/internal/healthz"
	"github.com/Sabbir185/crawling/pkg/httpx"
)

type Dependencies struct {
	Cnf *config.Config
}

func RegisterRoutes(deps *Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	healthz.Routes(mux)
	mux.HandleFunc("/", notFoundHandler)

	return mux
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	httpx.SendError(
		w,
		http.StatusNotFound,
		httpx.CodeNotFound,
		"The requested route was not found",
		nil,
	)
}
