package chrony

import "time"

// Tracking represents output from `chronyc -c tracking`.
type Tracking struct {
	ReferenceID    string    `json:"reference_id"`
	ReferenceName  string    `json:"reference_name"`
	Stratum        int       `json:"stratum"`
	RefTimeUTC     time.Time `json:"ref_time_utc"`
	SystemTime     float64   `json:"system_time_seconds"`
	LastOffset     float64   `json:"last_offset_seconds"`
	RMSOffset      float64   `json:"rms_offset_seconds"`
	FrequencyPPM   float64   `json:"frequency_ppm"`
	ResidualFreq   float64   `json:"residual_freq_ppm"`
	SkewPPM        float64   `json:"skew_ppm"`
	RootDelay      float64   `json:"root_delay_seconds"`
	RootDispersion float64   `json:"root_dispersion_seconds"`
	UpdateInterval float64   `json:"update_interval_seconds"`
	LeapStatus     string    `json:"leap_status"`
	Synchronized   bool      `json:"synchronized"`
}

// Source combines output from `chronyc -c sources`, `sourcestats`, and `authdata`.
type Source struct {
	Mode           string  `json:"mode"`            // ^ server, = peer, # refclock
	State          string  `json:"state"`           // *, +, -, ?, x, ~
	StateLabel     string  `json:"state_label"`     // human-readable state
	Name           string  `json:"name"`
	Stratum        int     `json:"stratum"`
	Poll           int     `json:"poll"`            // log2 seconds
	PollSeconds    int     `json:"poll_seconds"`
	ReachOctal     int     `json:"reach_octal"`     // e.g. 377
	ReachPercent   float64 `json:"reach_percent"`   // 0..100 based on 8-bit reach register
	LastRxSeconds  *int64  `json:"last_rx_seconds"` // nil if "-"
	AdjustedOffset float64 `json:"adjusted_offset_seconds"`
	MeasuredOffset float64 `json:"measured_offset_seconds"`
	ErrorMargin    float64 `json:"error_margin_seconds"`

	// Enriched from sourcestats
	Samples     int     `json:"samples,omitempty"`
	SpanSeconds int     `json:"span_seconds,omitempty"`
	StdDev      float64 `json:"std_dev_seconds,omitempty"`

	// Enriched from authdata
	AuthMode   string `json:"auth_mode,omitempty"` // NTS, Sym, or empty
	NTSCookies int    `json:"nts_cookies,omitempty"`
	NTSKeyLen  int    `json:"nts_key_len,omitempty"`
	NTSNAKs    int    `json:"nts_naks,omitempty"`
}

// SourceStats represents output from `chronyc -c sourcestats`.
type SourceStats struct {
	Name        string  `json:"name"`
	NP          int     `json:"np"`
	NR          int     `json:"nr"`
	SpanSeconds int     `json:"span_seconds"`
	Frequency   float64 `json:"frequency_ppm"`
	FreqSkew    float64 `json:"freq_skew_ppm"`
	Offset      float64 `json:"offset_seconds"`
	StdDev      float64 `json:"std_dev_seconds"`
}

// AuthData represents output from `chronyc -c authdata`.
type AuthData struct {
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	KeyID   int    `json:"key_id"`
	Type    int    `json:"type"`
	KeyLen  int    `json:"key_len"`
	LastSec *int64 `json:"last_seconds"`
	Atmp    int    `json:"attempts"`
	NAK     int    `json:"nak"`
	Cookies int    `json:"cookies"`
	CookLen int    `json:"cookie_len"`
}

// ServerStats represents output from `chronyc -c serverstats`.
type ServerStats struct {
	Available             bool   `json:"available"`
	NTPPacketsReceived    uint64 `json:"ntp_packets_received"`
	NTPPacketsDropped     uint64 `json:"ntp_packets_dropped"`
	CmdPacketsReceived    uint64 `json:"cmd_packets_received"`
	CmdPacketsDropped     uint64 `json:"cmd_packets_dropped"`
	ClientLogDropped      uint64 `json:"client_log_dropped"`
	NTSKEAccepted         uint64 `json:"nts_ke_accepted"`
	NTSKEDropped          uint64 `json:"nts_ke_dropped"`
	AuthenticatedNTPPkts  uint64 `json:"authenticated_ntp_packets"`
	InterleavedNTPPackets uint64 `json:"interleaved_ntp_packets"`
}

// ClientEntry represents a single row from `chronyc -c clients`.
type ClientEntry struct {
	Address        string `json:"address"`
	NTPPackets     uint64 `json:"ntp_packets"`
	NTPDropped     uint64 `json:"ntp_dropped"`
	NTPInterval    int    `json:"ntp_interval"`
	LastNTPSeconds *int64 `json:"last_ntp_seconds"`
	CmdPackets     uint64 `json:"cmd_packets"`
	CmdDropped     uint64 `json:"cmd_dropped"`
}

// Snapshot is a complete point-in-time status of chronyd.
type Snapshot struct {
	CollectedAt      time.Time     `json:"collected_at"`
	Hostname         string        `json:"hostname"`
	Mode             string        `json:"mode"` // "live" or "mock"
	Healthy          bool          `json:"healthy"`
	Error            string        `json:"error,omitempty"`
	Tracking         Tracking      `json:"tracking"`
	Sources          []Source      `json:"sources"`
	ServerStats      ServerStats   `json:"server_stats"`
	Clients          []ClientEntry `json:"clients"`
	ClientsAvailable bool          `json:"clients_available"`
	Warnings         []string      `json:"warnings,omitempty"`
}
