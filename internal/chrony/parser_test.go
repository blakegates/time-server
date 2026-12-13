package chrony

import (
	"math"
	"testing"
)

func TestParseTracking(t *testing.T) {
	raw := "A29FC801,162.159.200.1,2,1715000000.500000000,0.000045123,-0.000012345,0.000091234,-4.125,0.002,0.085,0.011200,0.000640,64.2,Normal\n"
	tr, err := ParseTracking(raw)
	if err != nil {
		t.Fatalf("ParseTracking returned error: %v", err)
	}
	if tr.ReferenceID != "A29FC801" || tr.ReferenceName != "162.159.200.1" {
		t.Fatalf("unexpected ref: %+v", tr)
	}
	if tr.Stratum != 2 {
		t.Fatalf("expected stratum 2, got %d", tr.Stratum)
	}
	if !tr.Synchronized {
		t.Fatalf("expected Synchronized=true")
	}
	if math.Abs(tr.SystemTime-0.000045123) > 1e-12 {
		t.Fatalf("unexpected system time: %g", tr.SystemTime)
	}
	if tr.LeapStatus != "Normal" {
		t.Fatalf("unexpected leap status: %q", tr.LeapStatus)
	}
}

func TestParseTrackingUnsynchronized(t *testing.T) {
	raw := "00000000,,0,0.000000000,0.000000000,0.000000000,0.000000000,0.000,0.000,0.000,0.000000,0.000000,0.0,Not synchronised\n"
	tr, err := ParseTracking(raw)
	if err != nil {
		t.Fatalf("ParseTracking returned error: %v", err)
	}
	if tr.Synchronized {
		t.Fatalf("expected Synchronized=false for unsynced output")
	}
}

func TestParseSourcesAndMerge(t *testing.T) {
	sourcesRaw := `^,*,162.159.200.1,1,6,377,24,0.000042,0.000050,0.000410
^,+,194.58.202.20,1,6,357,-,0.000110,0.000120,0.000900
`
	statsRaw := `162.159.200.1,24,12,1536,-4.12,0.08,0.000040,0.000075
`
	authRaw := `162.159.200.1,NTS,1,15,256,24,0,0,8,100
194.58.202.20,-,0,0,0,-,0,0,0,0
`

	sources, err := ParseSources(sourcesRaw)
	if err != nil {
		t.Fatalf("ParseSources error: %v", err)
	}
	if len(sources) != 2 {
		t.Fatalf("expected 2 sources, got %d", len(sources))
	}
	if sources[0].ReachPercent != 100 {
		t.Fatalf("expected reach 100%% for octal 377, got %g", sources[0].ReachPercent)
	}
	if sources[1].ReachPercent != 87.5 {
		t.Fatalf("expected reach 87.5%% for octal 357, got %g", sources[1].ReachPercent)
	}
	if sources[1].LastRxSeconds != nil {
		t.Fatalf("expected nil LastRxSeconds for '-', got %v", *sources[1].LastRxSeconds)
	}

	stats, err := ParseSourceStats(statsRaw)
	if err != nil {
		t.Fatalf("ParseSourceStats error: %v", err)
	}
	auth, err := ParseAuthData(authRaw)
	if err != nil {
		t.Fatalf("ParseAuthData error: %v", err)
	}

	merged := MergeSourceDetails(sources, stats, auth)
	if merged[0].AuthMode != "NTS" || merged[0].NTSCookies != 8 || merged[0].Samples != 24 {
		t.Fatalf("unexpected merged source[0]: %+v", merged[0])
	}
	if merged[1].AuthMode != "" {
		t.Fatalf("expected empty AuthMode for '-', got %q", merged[1].AuthMode)
	}
}

func TestParseServerStatsAndClients(t *testing.T) {
	ssRaw := "14820,2,412,0,0,4,0,924,0\n"
	ss, err := ParseServerStats(ssRaw)
	if err != nil {
		t.Fatalf("ParseServerStats error: %v", err)
	}
	if !ss.Available || ss.NTPPacketsReceived != 14820 || ss.NTSKEAccepted != 4 {
		t.Fatalf("unexpected serverstats: %+v", ss)
	}

	clientsRaw := `192.168.1.10,3890,0,6,0,22,0,0,0,-
192.168.1.25,2945,1,7,0,51,0,0,0,-
`
	clients, err := ParseClients(clientsRaw)
	if err != nil {
		t.Fatalf("ParseClients error: %v", err)
	}
	if len(clients) != 2 {
		t.Fatalf("expected 2 clients, got %d", len(clients))
	}
	if clients[0].Address != "192.168.1.10" || clients[0].NTPPackets != 3890 || clients[0].LastNTPSeconds == nil || *clients[0].LastNTPSeconds != 22 {
		t.Fatalf("unexpected client[0]: %+v", clients[0])
	}
}
