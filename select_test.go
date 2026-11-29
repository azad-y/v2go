package main

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"v2ray-config-aggregator/internal/tester"
)

func results(protocol string, n int) []tester.Result {
	var out []tester.Result
	for i := range n {
		out = append(out, tester.Result{Link: fmt.Sprintf("%s://k@h%d:1", protocol, i), DelayMs: i + 1})
	}
	return out
}

func counts(rs []tester.Result) map[string]int {
	n := map[string]int{}
	for _, r := range rs {
		n[protocolOf(r.Link)]++
	}
	return n
}

func TestSelectByQuota(t *testing.T) {
	var all []tester.Result
	for _, p := range []string{"vmess", "ss", "trojan", "hy2", "wireguard", "vless"} {
		all = append(all, results(p, 100)...)
	}
	// vmess has no share, but is only here to show the shortlist drops it
	got := counts(selectByQuota(shortlist(all, 100), 100))
	if fmt.Sprint(got) != "map[hy2:10 ss:15 trojan:10 vless:40 wireguard:25]" {
		t.Errorf("full: %v", got)
	}

	short := append(results("wireguard", 5), results("vless", 100)...)
	if got := counts(selectByQuota(short, 100)); got["wireguard"] != 5 || got["vless"] != 95 {
		t.Errorf("shortfall: %v", got)
	}
}

func TestScorePrefersStable(t *testing.T) {
	steady := tester.Metrics{PingMs: 300, JitterMs: 10, SpeedKBs: 500}
	flaky := tester.Metrics{PingMs: 200, JitterMs: 300, Loss: 0.3, SpeedKBs: 500, SpeedVar: 1}
	if score(steady, 0.5) <= score(flaky, 0.5) {
		t.Error("a faster but unstable config outranked a steady one")
	}
}

func TestHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "h.json")
	h, err := loadHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	a, b := "vless://id@a.com:1", "vless://id@b.com:1"
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	h.update([]string{a, b}, map[string]bool{a: true}, start)
	h.update([]string{a, b}, map[string]bool{a: true}, start.Add(24*time.Hour))
	if err := h.save(path); err != nil {
		t.Fatal(err)
	}
	if h, err = loadHistory(path); err != nil {
		t.Fatal(err)
	}
	if len(h) != 1 {
		t.Fatalf("a server that never worked was stored: %d", len(h))
	}
	if up, streak := h.uptime(a, start.Add(24*time.Hour)); up < 0.6 || streak != 24*time.Hour {
		t.Errorf("uptime %v streak %v", up, streak)
	}
	h.update(nil, nil, start.Add(30*24*time.Hour))
	if len(h) != 0 {
		t.Error("old entry kept")
	}
}
