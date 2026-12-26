package job

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Sabbir185/crawling/internal/export"
	"github.com/Sabbir185/crawling/pkg/httpx"
)

type handler struct {
	service    Service
	trustProxy bool
}

func (h *handler) Limits(w http.ResponseWriter, r *http.Request) {
	httpx.SendSuccess(w, http.StatusOK, httpx.CodeDataFetch, "Limits fetched", h.service.Limits())
}

func (h *handler) Create(w http.ResponseWriter, r *http.Request) {
	var payload CreateRequest
	if err := httpx.DecodeBody(r, &payload); err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	created, err := h.service.Create(r.Context(), httpx.ClientIP(r, h.trustProxy), &payload)
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	httpx.SendSuccess(w, http.StatusAccepted, httpx.CodeDataCreated, "The job was created", created)
}

func (h *handler) Get(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	httpx.SendSuccess(w, http.StatusOK, httpx.CodeDataFetch, "Job fetched", found)
}

func (h *handler) Records(w http.ResponseWriter, r *http.Request) {
	records, err := h.service.Records(r.Context(), r.PathValue("id"))
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	httpx.SendSuccess(w, http.StatusOK, httpx.CodeDataFetch, "Records fetched", records)
}

func (h *handler) Cancel(w http.ResponseWriter, r *http.Request) {
	cancelled, err := h.service.Cancel(r.Context(), r.PathValue("id"))
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	httpx.SendSuccess(w, http.StatusOK, httpx.CodeDataUpdated, "The job was cancelled", cancelled)
}

func (h *handler) Export(w http.ResponseWriter, r *http.Request) {
	format, err := export.ParseFormat(r.URL.Query().Get("format"))
	if err != nil {
		httpx.SendAppError(w, r, httpx.NewAppError(http.StatusBadRequest, httpx.CodeValidationError, err.Error(), nil))
		return
	}
	report, err := h.service.Report(r.Context(), r.PathValue("id"))
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	file, err := export.Build(report, format)
	if err != nil {
		httpx.SendAppError(w, r, err)
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, file.Name))
	w.Header().Set("Cache-Control", "no-store")
	if err := file.Send(w); err != nil {
		slog.WarnContext(r.Context(), "export was not fully sent", "job_id", r.PathValue("id"), "error", err)
	}
}
