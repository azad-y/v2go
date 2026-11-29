package main

import (
	"cmp"
	"slices"
	"time"

	"v2ray-config-aggregator/internal/tester"
)

// quotas is each protocol's share of the published list, in percent. A
// protocol without a share is not tested at all.
var quotas = []struct {
	protocol string
	percent  int
}{
	{"vless", 40},
	{"wireguard", 25},
	{"ss", 15},
	{"trojan", 10},
	{"hy2", 10},
}

const (
	deepConcurrency = 20
	// A config that fails more pings than this is unstable and not published.
	maxLoss = 0.3
)

func testedProtocols() []string {
	names := make([]string, len(quotas))
	for i, q := range quotas {
		names[i] = q.protocol
	}
	return names
}

var deepConfig = tester.DeepConfig{
	PingURL: testURL,
	DownloadURLs: []string{
		"https://speed.cloudflare.com/__down?bytes=1000000",
		// Cloudflare Workers based configs cannot reach Cloudflare itself.
		"http://cachefly.cachefly.net/1mb.test",
	},
	Duration:  30 * time.Second,
	Interval:  3 * time.Second,
	Downloads: 3,
	MaxBytes:  1_000_000,
	Timeout:   5 * time.Second,
}

// shortlist picks, per protocol, twice as many of the quickest configs as the
// protocol may publish: the candidates worth the slow deep test.
func shortlist(working []tester.Result, limit int) []tester.Result {
	sorted := slices.Clone(working)
	slices.SortStableFunc(sorted, func(a, b tester.Result) int { return cmp.Compare(a.DelayMs, b.DelayMs) })

	room := map[string]int{}
	for _, q := range quotas {
		room[q.protocol] = 2 * limit * q.percent / 100
	}
	var out []tester.Result
	for _, r := range sorted {
		if p := protocolOf(r.Link); room[p] > 0 {
			room[p]--
			out = append(out, r)
		}
	}
	return out
}

// score rates a config from 0 to 100. uptime is the share of recent runs in
// which it worked.
func score(m tester.Metrics, uptime float64) float64 {
	lower := func(v, half float64) float64 { return half / (half + v) } // 1 is best
	return 35*(1-m.Loss) +
		20*lower(float64(m.PingMs), 500) +
		15*lower(float64(m.JitterMs), 100) +
		15*(1-lower(m.SpeedKBs, 500)) +
		5*lower(m.SpeedVar, 0.5) +
		10*uptime
}

// selectByQuota takes configs, best first, up to each protocol's share of
// limit. Places a protocol cannot fill go to VLESS, then to whatever ranks
// highest. The result keeps the best-first order.
func selectByQuota(ranked []tester.Result, limit int) []tester.Result {
	room := map[string]int{}
	for _, q := range quotas {
		room[q.protocol] = limit * q.percent / 100
	}
	taken := make([]bool, len(ranked))
	count := 0
	take := func(wanted func(protocol string) bool) {
		for i, r := range ranked {
			if count < limit && !taken[i] && wanted(protocolOf(r.Link)) {
				taken[i] = true
				count++
			}
		}
	}
	take(func(p string) bool {
		if room[p] == 0 {
			return false
		}
		room[p]--
		return true
	})
	take(func(p string) bool { return p == "vless" })
	take(func(string) bool { return true })

	var out []tester.Result
	for i, r := range ranked {
		if taken[i] {
			out = append(out, r)
		}
	}
	return out
}
