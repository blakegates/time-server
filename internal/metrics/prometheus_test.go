package metrics

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/blakegates/time-server/internal/chrony"
)

func TestWritePrometheus(t *testing.T) {
	mock := chrony.NewMockClient()
	snap := mock.Collect(context.Background())

	var buf bytes.Buffer
	WritePrometheus(&buf, snap)
	out := buf.String()

	expectedSubstrings := []string{
		"timeserver_up 1",
		"timeserver_stratum 2",
		"timeserver_offset_seconds ",
		"timeserver_root_dispersion_seconds ",
		`timeserver_sources_total{state="selected"} 1`,
		`timeserver_source_nts_cookies{source="time.cloudflare.com"} 8`,
		"timeserver_ntp_packets_received_total ",
		"timeserver_clients_active 5",
	}

	for _, sub := range expectedSubstrings {
		if !strings.Contains(out, sub) {
			t.Errorf("expected Prometheus output to contain %q, got:\n%s", sub, out)
		}
	}
}
