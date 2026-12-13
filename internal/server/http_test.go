package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/blakegates/time-server/internal/chrony"
	"github.com/blakegates/time-server/internal/collector"
)

func TestEndpointsHealthy(t *testing.T) {
	poller := collector.NewPoller(chrony.NewMockClient(), 5*time.Second, 10, "test")
	poller.PollOnce(context.Background())
	handler := NewHandler(poller)

	// Dashboard HTML
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "NTP Time Server") {
		t.Fatalf("unexpected / response: code=%d", rec.Code)
	}

	// JSON Status
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/status", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected /api/v1/status code=%d", rec.Code)
	}
	var st collector.State
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("invalid status json: %v", err)
	}
	if !st.Snapshot.Healthy || st.Snapshot.Tracking.Stratum != 2 {
		t.Fatalf("unexpected status payload: %+v", st.Snapshot)
	}

	// HTTP Time API
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/time", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"synchronized":true`) {
		t.Fatalf("unexpected /api/v1/time response: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Healthcheck
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", rec.Code)
	}

	// Prometheus metrics
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "timeserver_up 1") {
		t.Fatalf("unexpected /metrics response: code=%d", rec.Code)
	}
}

type unhealthyProvider struct{}

func (unhealthyProvider) State() collector.State {
	return collector.State{
		Snapshot: chrony.Snapshot{
			Healthy: false,
			Error:   "chronyd unreachable",
		},
	}
}

func TestHealthzUnhealthyReturns503(t *testing.T) {
	handler := NewHandler(unhealthyProvider{})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on unhealthy /healthz, got %d", rec.Code)
	}
}
