package internal

import (
	"net/http"

	"github.com/Sabbir185/crawling/internal/healthz"
	"github.com/Sabbir185/crawling/internal/job"
	"github.com/Sabbir185/crawling/pkg/httpx"
)

func RegisterRoutes(jobs job.Deps) *http.ServeMux {
	mux := http.NewServeMux()

	healthz.Routes(mux)
	job.Routes(mux, jobs)
	mux.HandleFunc("/", notFoundHandler)

	return mux
}

func notFoundHandler(w http.ResponseWriter, r *http.Request) {
	httpx.SendError(w, http.StatusNotFound, httpx.CodeNotFound, "The requested route was not found", nil)
}
