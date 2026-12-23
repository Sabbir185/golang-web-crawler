package middleware

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
)

type ctxKey int

const requestStateKey ctxKey = iota

const (
	RequestIDHeader    = "X-Request-ID"
	maxRequestIDLength = 64
)

type requestState struct {
	id    string
	mu    sync.Mutex
	route string
}

func RequestId(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !validRequestID(id) {
			id = uuid.NewString()
		}
		w.Header().Set(RequestIDHeader, id)
		ctx := context.WithValue(r.Context(), requestStateKey, &requestState{id: id})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func validRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLength {
		return false
	}
	for _, char := range id {
		isAlphanumeric := (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9')
		if !isAlphanumeric && !strings.ContainsRune("-_.:", char) {
			return false
		}
	}
	return true
}

func stateFrom(ctx context.Context) *requestState {
	state, _ := ctx.Value(requestStateKey).(*requestState)
	return state
}

func RequestIdFromContext(ctx context.Context) string {
	if state := stateFrom(ctx); state != nil {
		return state.id
	}
	return ""
}

func RouteFromContext(ctx context.Context) string {
	if state := stateFrom(ctx); state != nil {
		state.mu.Lock()
		defer state.mu.Unlock()
		return state.route
	}
	return ""
}

func TrackRoute(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if state := stateFrom(r.Context()); state != nil {
			route := ""
			if _, pattern := mux.Handler(r); pattern != "" {
				if _, path, found := strings.Cut(pattern, " "); found {
					pattern = path
				}
				route = pattern
			}
			state.mu.Lock()
			state.route = route
			state.mu.Unlock()
		}
		mux.ServeHTTP(w, r)
	})
}

