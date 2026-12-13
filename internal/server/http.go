package server

import (
	"embed"
	"encoding/json"
	"net/http"
	"time"

	"github.com/blakegates/time-server/internal/collector"
	"github.com/blakegates/time-server/internal/metrics"
)

//go:embed web/index.html
var webFS embed.FS

// Provider supplies current chrony state to HTTP handlers.
type Provider interface {
	State() collector.State
}

// NewHandler constructs the HTTP router for the dashboard, JSON API, healthcheck, and Prometheus metrics.
func NewHandler(provider Provider) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, err := webFS.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "dashboard asset missing", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("GET /api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		state := provider.State()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		_ = enc.Encode(state)
	})

	mux.HandleFunc("GET /api/v1/time", func(w http.ResponseWriter, r *http.Request) {
		state := provider.State()
		now := time.Now().UTC()
		resp := map[string]any{
			"rfc3339_nano":   now.Format(time.RFC3339Nano),
			"unix_seconds":   now.Unix(),
			"unix_nano":      now.UnixNano(),
			"stratum":        state.Snapshot.Tracking.Stratum,
			"synchronized":   state.Snapshot.Tracking.Synchronized,
			"offset_seconds": state.Snapshot.Tracking.SystemTime,
			"reference":      state.Snapshot.Tracking.ReferenceName,
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(resp)
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		state := provider.State()
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if !state.Snapshot.Healthy {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"healthy":      state.Snapshot.Healthy,
			"synchronized": state.Snapshot.Tracking.Synchronized,
			"stratum":      state.Snapshot.Tracking.Stratum,
			"leap_status":  state.Snapshot.Tracking.LeapStatus,
			"error":        state.Snapshot.Error,
		})
	})

	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) {
		state := provider.State()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		metrics.WritePrometheus(w, state.Snapshot)
	})

	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
