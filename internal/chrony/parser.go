package chrony

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"math/bits"
	"strconv"
	"strings"
	"time"
)

// ParseTracking parses the single-line CSV output of `chronyc -c tracking`.
func ParseTracking(raw string) (Tracking, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse tracking csv: %w", err)
	}
	if len(rows) == 0 {
		return Tracking{}, fmt.Errorf("empty tracking output")
	}
	f := rows[0]
	if len(f) < 14 {
		return Tracking{}, fmt.Errorf("expected at least 14 tracking fields, got %d", len(f))
	}

	stratum, err := strconv.Atoi(strings.TrimSpace(f[2]))
	if err != nil {
		return Tracking{}, fmt.Errorf("parse stratum: %w", err)
	}
	refTimeFloat, err := strconv.ParseFloat(strings.TrimSpace(f[3]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse ref time: %w", err)
	}
	sec, frac := math.Modf(refTimeFloat)
	refTime := time.Unix(int64(sec), int64(frac*1e9)).UTC()

	sysTime, err := strconv.ParseFloat(strings.TrimSpace(f[4]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse system time: %w", err)
	}
	lastOffset, err := strconv.ParseFloat(strings.TrimSpace(f[5]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse last offset: %w", err)
	}
	rmsOffset, err := strconv.ParseFloat(strings.TrimSpace(f[6]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse rms offset: %w", err)
	}
	freq, err := strconv.ParseFloat(strings.TrimSpace(f[7]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse frequency: %w", err)
	}
	residFreq, err := strconv.ParseFloat(strings.TrimSpace(f[8]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse residual freq: %w", err)
	}
	skew, err := strconv.ParseFloat(strings.TrimSpace(f[9]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse skew: %w", err)
	}
	rootDelay, err := strconv.ParseFloat(strings.TrimSpace(f[10]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse root delay: %w", err)
	}
	rootDisp, err := strconv.ParseFloat(strings.TrimSpace(f[11]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse root dispersion: %w", err)
	}
	updateInt, err := strconv.ParseFloat(strings.TrimSpace(f[12]), 64)
	if err != nil {
		return Tracking{}, fmt.Errorf("parse update interval: %w", err)
	}

	leap := strings.TrimSpace(f[13])
	synced := stratum > 0 && stratum < 16 && !strings.EqualFold(leap, "Not synchronised")

	return Tracking{
		ReferenceID:    strings.TrimSpace(f[0]),
		ReferenceName:  strings.TrimSpace(f[1]),
		Stratum:        stratum,
		RefTimeUTC:     refTime,
		SystemTime:     sysTime,
		LastOffset:     lastOffset,
		RMSOffset:      rmsOffset,
		FrequencyPPM:   freq,
		ResidualFreq:   residFreq,
		SkewPPM:        skew,
		RootDelay:      rootDelay,
		RootDispersion: rootDisp,
		UpdateInterval: updateInt,
		LeapStatus:     leap,
		Synchronized:   synced,
	}, nil
}

// ParseSources parses the CSV output of `chronyc -c sources`.
func ParseSources(raw string) ([]Source, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return nil, fmt.Errorf("parse sources csv: %w", err)
	}
	sources := make([]Source, 0, len(rows))
	for _, f := range rows {
		if len(f) < 10 {
			continue
		}
		stratum, _ := strconv.Atoi(strings.TrimSpace(f[3]))
		poll, _ := strconv.Atoi(strings.TrimSpace(f[4]))
		reachOctalStr := strings.TrimSpace(f[5])
		reachOctalDisplay, _ := strconv.Atoi(reachOctalStr)
		reachBits, _ := strconv.ParseUint(reachOctalStr, 8, 8)
		reachPct := float64(bits.OnesCount8(uint8(reachBits))) / 8.0 * 100.0

		lastRx := parseOptionalInt64(f[6])
		adjOffset, _ := strconv.ParseFloat(strings.TrimSpace(f[7]), 64)
		measOffset, _ := strconv.ParseFloat(strings.TrimSpace(f[8]), 64)
		errMargin, _ := strconv.ParseFloat(strings.TrimSpace(f[9]), 64)

		pollSec := 0
		if poll >= 0 && poll <= 20 {
			pollSec = 1 << uint(poll)
		}

		state := strings.TrimSpace(f[1])
		sources = append(sources, Source{
			Mode:           strings.TrimSpace(f[0]),
			State:          state,
			StateLabel:     sourceStateLabel(state),
			Name:           strings.TrimSpace(f[2]),
			Stratum:        stratum,
			Poll:           poll,
			PollSeconds:    pollSec,
			ReachOctal:     reachOctalDisplay,
			ReachPercent:   reachPct,
			LastRxSeconds:  lastRx,
			AdjustedOffset: adjOffset,
			MeasuredOffset: measOffset,
			ErrorMargin:    errMargin,
		})
	}
	return sources, nil
}

// ParseSourceStats parses the CSV output of `chronyc -c sourcestats`.
func ParseSourceStats(raw string) ([]SourceStats, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return nil, fmt.Errorf("parse sourcestats csv: %w", err)
	}
	stats := make([]SourceStats, 0, len(rows))
	for _, f := range rows {
		if len(f) < 8 {
			continue
		}
		np, _ := strconv.Atoi(strings.TrimSpace(f[1]))
		nr, _ := strconv.Atoi(strings.TrimSpace(f[2]))
		span, _ := strconv.Atoi(strings.TrimSpace(f[3]))
		freq, _ := strconv.ParseFloat(strings.TrimSpace(f[4]), 64)
		skew, _ := strconv.ParseFloat(strings.TrimSpace(f[5]), 64)
		offset, _ := strconv.ParseFloat(strings.TrimSpace(f[6]), 64)
		stdDev, _ := strconv.ParseFloat(strings.TrimSpace(f[7]), 64)
		stats = append(stats, SourceStats{
			Name:        strings.TrimSpace(f[0]),
			NP:          np,
			NR:          nr,
			SpanSeconds: span,
			Frequency:   freq,
			FreqSkew:    skew,
			Offset:      offset,
			StdDev:      stdDev,
		})
	}
	return stats, nil
}

// ParseAuthData parses the CSV output of `chronyc -c authdata`.
func ParseAuthData(raw string) ([]AuthData, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return nil, fmt.Errorf("parse authdata csv: %w", err)
	}
	items := make([]AuthData, 0, len(rows))
	for _, f := range rows {
		if len(f) < 10 {
			continue
		}
		mode := strings.TrimSpace(f[1])
		if mode == "-" {
			mode = ""
		}
		keyID, _ := strconv.Atoi(strings.TrimSpace(f[2]))
		aType, _ := strconv.Atoi(strings.TrimSpace(f[3]))
		kLen, _ := strconv.Atoi(strings.TrimSpace(f[4]))
		lastSec := parseOptionalInt64(f[5])
		atmp, _ := strconv.Atoi(strings.TrimSpace(f[6]))
		nak, _ := strconv.Atoi(strings.TrimSpace(f[7]))
		cook, _ := strconv.Atoi(strings.TrimSpace(f[8]))
		cLen, _ := strconv.Atoi(strings.TrimSpace(f[9]))

		items = append(items, AuthData{
			Name:    strings.TrimSpace(f[0]),
			Mode:    mode,
			KeyID:   keyID,
			Type:    aType,
			KeyLen:  kLen,
			LastSec: lastSec,
			Atmp:    atmp,
			NAK:     nak,
			Cookies: cook,
			CookLen: cLen,
		})
	}
	return items, nil
}

// ParseServerStats parses the single-line CSV output of `chronyc -c serverstats`.
func ParseServerStats(raw string) (ServerStats, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return ServerStats{}, fmt.Errorf("parse serverstats csv: %w", err)
	}
	if len(rows) == 0 {
		return ServerStats{}, fmt.Errorf("empty serverstats output")
	}
	f := rows[0]
	if len(f) < 5 {
		return ServerStats{}, fmt.Errorf("expected at least 5 serverstats fields, got %d", len(f))
	}

	getU64 := func(idx int) uint64 {
		if idx >= len(f) {
			return 0
		}
		v, _ := strconv.ParseUint(strings.TrimSpace(f[idx]), 10, 64)
		return v
	}

	return ServerStats{
		Available:             true,
		NTPPacketsReceived:    getU64(0),
		NTPPacketsDropped:     getU64(1),
		CmdPacketsReceived:    getU64(2),
		CmdPacketsDropped:     getU64(3),
		ClientLogDropped:      getU64(4),
		NTSKEAccepted:         getU64(5),
		NTSKEDropped:          getU64(6),
		AuthenticatedNTPPkts:  getU64(7),
		InterleavedNTPPackets: getU64(8),
	}, nil
}

// ParseClients parses the CSV output of `chronyc -c clients`.
func ParseClients(raw string) ([]ClientEntry, error) {
	rows, err := parseCSV(raw)
	if err != nil {
		return nil, fmt.Errorf("parse clients csv: %w", err)
	}
	clients := make([]ClientEntry, 0, len(rows))
	for _, f := range rows {
		if len(f) < 8 {
			continue
		}
		ntpPkts, _ := strconv.ParseUint(strings.TrimSpace(f[1]), 10, 64)
		ntpDrop, _ := strconv.ParseUint(strings.TrimSpace(f[2]), 10, 64)
		ntpInt, _ := strconv.Atoi(strings.TrimSpace(f[3]))
		lastNTP := parseOptionalInt64(f[5])
		cmdPkts, _ := strconv.ParseUint(strings.TrimSpace(f[6]), 10, 64)
		cmdDrop, _ := strconv.ParseUint(strings.TrimSpace(f[7]), 10, 64)

		clients = append(clients, ClientEntry{
			Address:        strings.TrimSpace(f[0]),
			NTPPackets:     ntpPkts,
			NTPDropped:     ntpDrop,
			NTPInterval:    ntpInt,
			LastNTPSeconds: lastNTP,
			CmdPackets:     cmdPkts,
			CmdDropped:     cmdDrop,
		})
	}
	return clients, nil
}

// MergeSourceDetails enriches parsed sources with sourcestats and authdata by name.
func MergeSourceDetails(sources []Source, stats []SourceStats, auth []AuthData) []Source {
	statByName := make(map[string]SourceStats, len(stats))
	for _, s := range stats {
		statByName[s.Name] = s
	}
	authByName := make(map[string]AuthData, len(auth))
	for _, a := range auth {
		authByName[a.Name] = a
	}

	merged := make([]Source, len(sources))
	for i, src := range sources {
		if st, ok := statByName[src.Name]; ok {
			src.Samples = st.NP
			src.SpanSeconds = st.SpanSeconds
			src.StdDev = st.StdDev
		}
		if au, ok := authByName[src.Name]; ok {
			src.AuthMode = au.Mode
			src.NTSCookies = au.Cookies
			src.NTSKeyLen = au.KeyLen
			src.NTSNAKs = au.NAK
		}
		merged[i] = src
	}
	return merged
}

func parseCSV(raw string) ([][]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	r := csv.NewReader(strings.NewReader(trimmed))
	r.FieldsPerRecord = -1
	var rows [][]string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) == 0 || (len(rec) == 1 && strings.TrimSpace(rec[0]) == "") {
			continue
		}
		rows = append(rows, rec)
	}
	return rows, nil
}

func parseOptionalInt64(s string) *int64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "-" {
		return nil
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func sourceStateLabel(state string) string {
	switch state {
	case "*":
		return "Selected"
	case "+":
		return "Combined"
	case "-":
		return "Not Combined"
	case "?":
		return "Unreachable"
	case "x":
		return "Falseticker"
	case "~":
		return "Too Variable"
	default:
		return "Unknown"
	}
}
