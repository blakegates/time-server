package chrony

import (
	"context"
	"math"
	"os"
	"sync"
	"time"
)

// MockClient generates realistic Stratum 2 + NTS telemetry for local UI testing
// and development without a running chronyd instance.
type MockClient struct {
	mu       sync.Mutex
	started  time.Time
	hostname string
	packets  uint64
}

// NewMockClient creates a simulated chrony telemetry provider.
func NewMockClient() *MockClient {
	host, _ := os.Hostname()
	if host == "" {
		host = "pve-ntp-01"
	}
	return &MockClient{
		started:  time.Now().UTC(),
		hostname: host + " (mock)",
		packets:  14820,
	}
}

// Collect returns a smoothly varying simulated Snapshot.
func (m *MockClient) Collect(_ context.Context) Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now().UTC()
	elapsed := now.Sub(m.started).Seconds()
	m.packets += 7

	// Smooth microsecond-level oscillation typical of a healthy Proxmox VM Stratum 2 server.
	sysOffset := 0.000042*math.Sin(elapsed/19.0) + 0.000018*math.Cos(elapsed/7.0)
	rmsOffset := 0.000085 + 0.000015*math.Abs(math.Sin(elapsed/23.0))
	rootDisp := 0.000620 + 0.000090*math.Abs(math.Cos(elapsed/31.0))

	i64 := func(v int64) *int64 { return &v }

	return Snapshot{
		CollectedAt: now,
		Hostname:    m.hostname,
		Mode:        "mock",
		Healthy:     true,
		Tracking: Tracking{
			ReferenceID:    "A29FC801",
			ReferenceName:  "time.cloudflare.com",
			Stratum:        2,
			RefTimeUTC:     now.Add(-28 * time.Second),
			SystemTime:     sysOffset,
			LastOffset:     sysOffset * 0.85,
			RMSOffset:      rmsOffset,
			FrequencyPPM:   -4.312,
			ResidualFreq:   0.004,
			SkewPPM:        0.089,
			RootDelay:      0.011420,
			RootDispersion: rootDisp,
			UpdateInterval: 64.2,
			LeapStatus:     "Normal",
			Synchronized:   true,
		},
		Sources: []Source{
			{
				Mode:           "^",
				State:          "*",
				StateLabel:     "Selected",
				Name:           "time.cloudflare.com",
				Stratum:        1,
				Poll:           6,
				PollSeconds:    64,
				ReachOctal:     377,
				ReachPercent:   100,
				LastRxSeconds:  i64(int64(math.Mod(elapsed, 64))),
				AdjustedOffset: sysOffset,
				MeasuredOffset: sysOffset + 0.000011,
				ErrorMargin:    0.000410,
				Samples:        24,
				SpanSeconds:    1536,
				StdDev:         0.000072,
				AuthMode:       "NTS",
				NTSCookies:     8,
				NTSKeyLen:      256,
			},
			{
				Mode:           "^",
				State:          "+",
				StateLabel:     "Combined",
				Name:           "nts.netnod.se",
				Stratum:        1,
				Poll:           6,
				PollSeconds:    64,
				ReachOctal:     377,
				ReachPercent:   100,
				LastRxSeconds:  i64(int64(math.Mod(elapsed+18, 64))),
				AdjustedOffset: -0.000112,
				MeasuredOffset: -0.000098,
				ErrorMargin:    0.000890,
				Samples:        22,
				SpanSeconds:    1408,
				StdDev:         0.000145,
				AuthMode:       "NTS",
				NTSCookies:     8,
				NTSKeyLen:      256,
			},
			{
				Mode:           "^",
				State:          "+",
				StateLabel:     "Combined",
				Name:           "ptbtime1.ptb.de",
				Stratum:        1,
				Poll:           7,
				PollSeconds:    128,
				ReachOctal:     377,
				ReachPercent:   100,
				LastRxSeconds:  i64(int64(math.Mod(elapsed+41, 128))),
				AdjustedOffset: 0.000245,
				MeasuredOffset: 0.000260,
				ErrorMargin:    0.001120,
				Samples:        18,
				SpanSeconds:    2304,
				StdDev:         0.000190,
				AuthMode:       "NTS",
				NTSCookies:     8,
				NTSKeyLen:      256,
			},
			{
				Mode:           "^",
				State:          "+",
				StateLabel:     "Combined",
				Name:           "ntppool1.time.nl",
				Stratum:        1,
				Poll:           7,
				PollSeconds:    128,
				ReachOctal:     377,
				ReachPercent:   100,
				LastRxSeconds:  i64(int64(math.Mod(elapsed+9, 128))),
				AdjustedOffset: -0.000178,
				MeasuredOffset: -0.000161,
				ErrorMargin:    0.001050,
				Samples:        16,
				SpanSeconds:    2048,
				StdDev:         0.000168,
				AuthMode:       "NTS",
				NTSCookies:     8,
				NTSKeyLen:      256,
			},
			{
				Mode:           "^",
				State:          "-",
				StateLabel:     "Not Combined",
				Name:           "2.pool.ntp.org",
				Stratum:        2,
				Poll:           8,
				PollSeconds:    256,
				ReachOctal:     377,
				ReachPercent:   100,
				LastRxSeconds:  i64(int64(math.Mod(elapsed+95, 256))),
				AdjustedOffset: 0.000612,
				MeasuredOffset: 0.000590,
				ErrorMargin:    0.002310,
				Samples:        12,
				SpanSeconds:    3072,
				StdDev:         0.000410,
			},
		},
		ServerStats: ServerStats{
			Available:            true,
			NTPPacketsReceived:   m.packets,
			NTPPacketsDropped:    2,
			CmdPacketsReceived:   412,
			CmdPacketsDropped:    0,
			ClientLogDropped:     0,
			NTSKEAccepted:        4,
			NTSKEDropped:         0,
			AuthenticatedNTPPkts: 924,
		},
		ClientsAvailable: true,
		Clients: []ClientEntry{
			{Address: "192.168.1.1", NTPPackets: 4210, NTPDropped: 0, NTPInterval: 6, LastNTPSeconds: i64(14)},
			{Address: "192.168.1.10", NTPPackets: 3890, NTPDropped: 0, NTPInterval: 6, LastNTPSeconds: i64(22)},
			{Address: "192.168.1.25", NTPPackets: 2945, NTPDropped: 0, NTPInterval: 7, LastNTPSeconds: i64(51)},
			{Address: "192.168.1.42", NTPPackets: 1980, NTPDropped: 1, NTPInterval: 7, LastNTPSeconds: i64(8)},
			{Address: "192.168.1.108", NTPPackets: 1120, NTPDropped: 0, NTPInterval: 8, LastNTPSeconds: i64(134)},
		},
	}
}
