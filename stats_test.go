package main

import (
	"strings"
	"testing"

	"v2ray-config-aggregator/internal/tester"
)

func TestPrintProtocolStats(t *testing.T) {
	good, bad := "hy2://pw@a.com:443", "hy2://b.com:443"
	passed := []tester.Result{{Link: good}}

	var b strings.Builder
	printProtocolStats(&b, []string{good, bad}, passed, nil)

	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("output:\n%s", b.String())
	}
	if got := strings.Join(strings.Fields(lines[1]), " "); got != "hy2 2 1 1 0" {
		t.Errorf("row = %q", got)
	}
}
