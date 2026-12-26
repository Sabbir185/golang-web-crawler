package job

import "net/http"

type Deps struct {
	Service    Service
	TrustProxy bool
}

func Routes(mux *http.ServeMux, deps Deps) {
	h := &handler{service: deps.Service, trustProxy: deps.TrustProxy}

	mux.HandleFunc("GET /api/v1/limits", h.Limits)
	mux.HandleFunc("POST /api/v1/jobs", h.Create)
	mux.HandleFunc("GET /api/v1/jobs/{id}", h.Get)
	mux.HandleFunc("GET /api/v1/jobs/{id}/records", h.Records)
	mux.HandleFunc("GET /api/v1/jobs/{id}/export", h.Export)
	mux.HandleFunc("POST /api/v1/jobs/{id}/cancel", h.Cancel)
}
