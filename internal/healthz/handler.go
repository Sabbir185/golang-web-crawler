package healthz

import (
	"net/http"

	"github.com/Sabbir185/crawling/pkg/httpx"
)

func Healthz(w http.ResponseWriter, r *http.Request) {
	httpx.SendSuccess(w, http.StatusOK, httpx.CodeDataFetch, "Service is healthy")
}

