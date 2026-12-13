package chrony

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"
)

// Client defines the interface for collecting chrony telemetry.
type Client interface {
	Collect(ctx context.Context) Snapshot
}

// ExecClient queries a local chronyd instance via the `chronyc` CLI.
type ExecClient struct {
	BinaryPath string
	Timeout    time.Duration
	Hostname   string
}

// NewExecClient creates a Client backed by the system `chronyc` binary.
func NewExecClient(binaryPath string, timeout time.Duration) *ExecClient {
	if binaryPath == "" {
		binaryPath = "chronyc"
	}
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	host, _ := os.Hostname()
	return &ExecClient{
		BinaryPath: binaryPath,
		Timeout:    timeout,
		Hostname:   host,
	}
}

func (c *ExecClient) run(ctx context.Context, args ...string) (string, error) {
	cmdCtx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()

	cmd := exec.CommandContext(cmdCtx, c.BinaryPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = strings.TrimSpace(stdout.String())
		}
		if errMsg != "" {
			return "", fmt.Errorf("%w: %s", err, errMsg)
		}
		return "", err
	}
	return stdout.String(), nil
}

// Collect gathers tracking, sources, sourcestats, authdata, serverstats, and clients.
func (c *ExecClient) Collect(ctx context.Context) Snapshot {
	snap := Snapshot{
		CollectedAt: time.Now().UTC(),
		Hostname:    c.Hostname,
		Mode:        "live",
		Sources:     []Source{},
		Clients:     []ClientEntry{},
	}

	trackingRaw, err := c.run(ctx, "-c", "tracking")
	if err != nil {
		snap.Error = fmt.Sprintf("chronyc tracking failed: %v", err)
		return snap
	}
	tracking, err := ParseTracking(trackingRaw)
	if err != nil {
		snap.Error = fmt.Sprintf("failed to parse tracking: %v", err)
		return snap
	}
	snap.Tracking = tracking
	snap.Healthy = tracking.Synchronized

	// Sources
	var sources []Source
	if raw, err := c.run(ctx, "-c", "sources"); err != nil {
		snap.Warnings = append(snap.Warnings, fmt.Sprintf("sources unavailable: %v", err))
	} else if parsed, err := ParseSources(raw); err != nil {
		snap.Warnings = append(snap.Warnings, fmt.Sprintf("sources parse error: %v", err))
	} else {
		sources = parsed
	}

	// SourceStats (optional enrichment)
	var stats []SourceStats
	if raw, err := c.run(ctx, "-c", "sourcestats"); err == nil {
		stats, _ = ParseSourceStats(raw)
	}

	// AuthData (NTS status; optional enrichment)
	var auth []AuthData
	if raw, err := c.run(ctx, "-c", "authdata"); err == nil {
		auth, _ = ParseAuthData(raw)
	}
	snap.Sources = MergeSourceDetails(sources, stats, auth)

	// ServerStats (requires _chrony/root socket access)
	if raw, err := c.run(ctx, "-c", "serverstats"); err != nil {
		snap.Warnings = append(snap.Warnings, "serverstats requires _chrony or root permissions")
	} else if ss, err := ParseServerStats(raw); err == nil {
		snap.ServerStats = ss
	}

	// Clients (requires _chrony/root socket access)
	if raw, err := c.run(ctx, "-c", "clients"); err != nil {
		snap.Warnings = append(snap.Warnings, "clients list requires _chrony or root permissions")
	} else if clients, err := ParseClients(raw); err == nil {
		// Sort by NTP packet count descending so busiest clients appear first.
		sort.Slice(clients, func(i, j int) bool {
			return clients[i].NTPPackets > clients[j].NTPPackets
		})
		snap.Clients = clients
		snap.ClientsAvailable = true
	}

	return snap
}
