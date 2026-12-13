package metrics

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/blakegates/time-server/internal/chrony"
)

// WritePrometheus writes chrony telemetry in Prometheus text exposition format.
func WritePrometheus(w io.Writer, snap chrony.Snapshot) {
	up := 0
	if snap.Error == "" && snap.Tracking.Synchronized {
		up = 1
	}

	writeMetricHeader(w, "timeserver_up", "1 if chrony is reachable and synchronized, 0 otherwise.", "gauge")
	fmt.Fprintf(w, "timeserver_up %d\n", up)

	writeMetricHeader(w, "timeserver_stratum", "Current NTP stratum of the time server.", "gauge")
	fmt.Fprintf(w, "timeserver_stratum %d\n", snap.Tracking.Stratum)

	writeMetricHeader(w, "timeserver_offset_seconds", "Estimated offset between system clock and NTP time in seconds.", "gauge")
	fmt.Fprintf(w, "timeserver_offset_seconds %g\n", snap.Tracking.SystemTime)

	writeMetricHeader(w, "timeserver_last_offset_seconds", "Estimated local offset on the last clock update in seconds.", "gauge")
	fmt.Fprintf(w, "timeserver_last_offset_seconds %g\n", snap.Tracking.LastOffset)

	writeMetricHeader(w, "timeserver_rms_offset_seconds", "Long-term average of the offset value in seconds.", "gauge")
	fmt.Fprintf(w, "timeserver_rms_offset_seconds %g\n", snap.Tracking.RMSOffset)

	writeMetricHeader(w, "timeserver_frequency_ppm", "Rate by which the system clock would drift in parts per million.", "gauge")
	fmt.Fprintf(w, "timeserver_frequency_ppm %g\n", snap.Tracking.FrequencyPPM)

	writeMetricHeader(w, "timeserver_skew_ppm", "Estimated error bound on the frequency in parts per million.", "gauge")
	fmt.Fprintf(w, "timeserver_skew_ppm %g\n", snap.Tracking.SkewPPM)

	writeMetricHeader(w, "timeserver_root_delay_seconds", "Total network path delay to the Stratum 1 reference in seconds.", "gauge")
	fmt.Fprintf(w, "timeserver_root_delay_seconds %g\n", snap.Tracking.RootDelay)

	writeMetricHeader(w, "timeserver_root_dispersion_seconds", "Total dispersion accumulated through all computers back to Stratum 1 in seconds.", "gauge")
	fmt.Fprintf(w, "timeserver_root_dispersion_seconds %g\n", snap.Tracking.RootDispersion)

	// Per-source metrics
	stateCounts := map[string]int{
		"selected":     0,
		"combined":     0,
		"not_combined": 0,
		"unreachable":  0,
		"falseticker":  0,
		"too_variable": 0,
	}
	for _, s := range snap.Sources {
		switch s.State {
		case "*":
			stateCounts["selected"]++
		case "+":
			stateCounts["combined"]++
		case "-":
			stateCounts["not_combined"]++
		case "?":
			stateCounts["unreachable"]++
		case "x":
			stateCounts["falseticker"]++
		case "~":
			stateCounts["too_variable"]++
		}
	}

	writeMetricHeader(w, "timeserver_sources_total", "Number of configured NTP sources by state.", "gauge")
	for _, st := range []string{"selected", "combined", "not_combined", "unreachable", "falseticker", "too_variable"} {
		fmt.Fprintf(w, "timeserver_sources_total{state=%q} %d\n", st, stateCounts[st])
	}

	if len(snap.Sources) > 0 {
		writeMetricHeader(w, "timeserver_source_offset_seconds", "Adjusted offset of each upstream NTP source in seconds.", "gauge")
		for _, s := range snap.Sources {
			fmt.Fprintf(w, "timeserver_source_offset_seconds{source=%s,stratum=%q,state=%s,auth=%s} %g\n",
				promQuote(s.Name), strconv.Itoa(s.Stratum), promQuote(s.State), promQuote(s.AuthMode), s.AdjustedOffset)
		}

		writeMetricHeader(w, "timeserver_source_reach_percent", "Reachability percentage (0-100) of each upstream NTP source.", "gauge")
		for _, s := range snap.Sources {
			fmt.Fprintf(w, "timeserver_source_reach_percent{source=%s,auth=%s} %g\n",
				promQuote(s.Name), promQuote(s.AuthMode), s.ReachPercent)
		}

		hasNTS := false
		for _, s := range snap.Sources {
			if s.AuthMode == "NTS" {
				hasNTS = true
				break
			}
		}
		if hasNTS {
			writeMetricHeader(w, "timeserver_source_nts_cookies", "Number of NTS cookies currently held for an authenticated upstream source.", "gauge")
			for _, s := range snap.Sources {
				if s.AuthMode == "NTS" {
					fmt.Fprintf(w, "timeserver_source_nts_cookies{source=%s} %d\n", promQuote(s.Name), s.NTSCookies)
				}
			}
		}
	}

	if snap.ServerStats.Available {
		writeMetricHeader(w, "timeserver_ntp_packets_received_total", "Total NTP packets received by chronyd.", "counter")
		fmt.Fprintf(w, "timeserver_ntp_packets_received_total %d\n", snap.ServerStats.NTPPacketsReceived)

		writeMetricHeader(w, "timeserver_ntp_packets_dropped_total", "Total NTP packets dropped by chronyd.", "counter")
		fmt.Fprintf(w, "timeserver_ntp_packets_dropped_total %d\n", snap.ServerStats.NTPPacketsDropped)

		writeMetricHeader(w, "timeserver_nts_ke_connections_accepted_total", "Total NTS-KE connections accepted by chronyd.", "counter")
		fmt.Fprintf(w, "timeserver_nts_ke_connections_accepted_total %d\n", snap.ServerStats.NTSKEAccepted)

		writeMetricHeader(w, "timeserver_authenticated_ntp_packets_total", "Total authenticated NTP packets served.", "counter")
		fmt.Fprintf(w, "timeserver_authenticated_ntp_packets_total %d\n", snap.ServerStats.AuthenticatedNTPPkts)
	}

	if snap.ClientsAvailable {
		writeMetricHeader(w, "timeserver_clients_active", "Number of clients recorded by chronyd.", "gauge")
		fmt.Fprintf(w, "timeserver_clients_active %d\n", len(snap.Clients))
	}
}

func writeMetricHeader(w io.Writer, name, help, metricType string) {
	fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, metricType)
}

func promQuote(s string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s)
	return `"` + escaped + `"`
}
