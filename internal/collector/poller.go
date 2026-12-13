package collector

import (
	"context"
	"sync"
	"time"

	"github.com/blakegates/time-server/internal/chrony"
)

// HistoryPoint stores a compact time-series sample for dashboard sparklines.
type HistoryPoint struct {
	Timestamp      time.Time `json:"timestamp"`
	SystemOffset   float64   `json:"system_offset_seconds"`
	RMSOffset      float64   `json:"rms_offset_seconds"`
	RootDispersion float64   `json:"root_dispersion_seconds"`
	FrequencyPPM   float64   `json:"frequency_ppm"`
	NTPPackets     uint64    `json:"ntp_packets_received"`
	ActiveClients  int       `json:"active_clients"`
	Healthy        bool      `json:"healthy"`
}

// State bundles the latest snapshot and recent historical points.
type State struct {
	Snapshot chrony.Snapshot `json:"snapshot"`
	History  []HistoryPoint  `json:"history"`
	Uptime   float64         `json:"uptime_seconds"`
	Version  string          `json:"version"`
}

// Poller periodically polls chrony and maintains an in-memory history ring buffer.
type Poller struct {
	client     chrony.Client
	interval   time.Duration
	maxHistory int
	startedAt  time.Time
	version    string

	mu       sync.RWMutex
	latest   chrony.Snapshot
	history  []HistoryPoint
	hasValue bool
}

// NewPoller initializes a new telemetry Poller.
func NewPoller(client chrony.Client, interval time.Duration, maxHistory int, version string) *Poller {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	if maxHistory <= 0 {
		maxHistory = 360 // 30 minutes at 5s interval
	}
	return &Poller{
		client:     client,
		interval:   interval,
		maxHistory: maxHistory,
		startedAt:  time.Now().UTC(),
		version:    version,
		history:    make([]HistoryPoint, 0, maxHistory),
	}
}

// PollOnce collects one snapshot immediately and appends it to history.
func (p *Poller) PollOnce(ctx context.Context) chrony.Snapshot {
	snap := p.client.Collect(ctx)
	pt := HistoryPoint{
		Timestamp:      snap.CollectedAt,
		SystemOffset:   snap.Tracking.SystemTime,
		RMSOffset:      snap.Tracking.RMSOffset,
		RootDispersion: snap.Tracking.RootDispersion,
		FrequencyPPM:   snap.Tracking.FrequencyPPM,
		NTPPackets:     snap.ServerStats.NTPPacketsReceived,
		ActiveClients:  len(snap.Clients),
		Healthy:        snap.Healthy,
	}

	p.mu.Lock()
	p.latest = snap
	p.hasValue = true
	if len(p.history) >= p.maxHistory {
		copy(p.history, p.history[1:])
		p.history[len(p.history)-1] = pt
	} else {
		p.history = append(p.history, pt)
	}
	p.mu.Unlock()

	return snap
}

// Run polls continuously until ctx is canceled.
func (p *Poller) Run(ctx context.Context) {
	p.mu.RLock()
	initialized := p.hasValue
	p.mu.RUnlock()
	if !initialized {
		p.PollOnce(ctx)
	}

	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.PollOnce(ctx)
		}
	}
}

// State returns a thread-safe copy of the latest snapshot and history.
func (p *Poller) State() State {
	p.mu.RLock()
	defer p.mu.RUnlock()

	histCopy := make([]HistoryPoint, len(p.history))
	copy(histCopy, p.history)

	return State{
		Snapshot: p.latest,
		History:  histCopy,
		Uptime:   time.Since(p.startedAt).Seconds(),
		Version:  p.version,
	}
}
