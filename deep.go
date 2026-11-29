package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"v2ray-config-aggregator/internal/tester"
)

const reportFile = "TEST_REPORT.md"

type measured struct {
	result  tester.Result
	metrics tester.Metrics
	uptime  float64
	streak  time.Duration
	score   float64
}

// rank drops unstable configs and orders the rest, best first.
func rank(results []tester.Result, metrics []tester.Metrics, h history, now time.Time) []measured {
	var out []measured
	for i, r := range results {
		m := metrics[i]
		if m.Loss > maxLoss {
			continue
		}
		uptime, streak := h.uptime(r.Link, now)
		out = append(out, measured{r, m, uptime, streak, score(m, uptime)})
	}
	slices.SortStableFunc(out, func(a, b measured) int { return cmp.Compare(b.score, a.score) })
	return out
}

// deepSelect runs the slow stage on the best of the working configs and
// returns what to publish, best first, with the measurements behind it.
func deepSelect(ctx context.Context, working []tester.Result, h history) ([]tester.Result, []measured) {
	candidates := shortlist(working, maxOutputConfigs)
	links := make([]string, len(candidates))
	for i, r := range candidates {
		links[i] = r.Link
	}
	fmt.Printf("Deep testing %d configs for %s each...\n", len(links), deepConfig.Duration)
	metrics := tester.DeepTest(ctx, links, deepConfig, deepConcurrency)

	ranked := rank(candidates, metrics, h, time.Now())
	fmt.Printf("%d/%d stayed stable\n", len(ranked), len(candidates))

	ordered := make([]tester.Result, len(ranked))
	byLink := map[string]measured{}
	for i, m := range ranked {
		ordered[i] = m.result
		byLink[m.result.Link] = m
	}
	published := selectByQuota(ordered, maxOutputConfigs)
	details := make([]measured, len(published))
	for i, r := range published {
		details[i] = byLink[r.Link]
	}
	return published, details
}

// writeReport lists the measurements in the order of the published configs.
func writeReport(w io.Writer, details []measured, now time.Time) {
	fmt.Fprintf(w, "# Test report\n\nGenerated on: %s. Measured from the machine that ran the test.\n\n", now.UTC().Format("2006-01-02 15:04 MST"))
	fmt.Fprintln(w, "| # | Protocol | Score | Ping ms | Jitter ms | Loss | Speed KB/s | Speed variation | Uptime hours |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|---|---|---|")
	for i, d := range details {
		fmt.Fprintf(w, "| %d | %s | %.0f | %d | %d | %.0f%% | %.0f | %.0f%% | %.0f |\n",
			i+1, protocolOf(d.result.Link), d.score, d.metrics.PingMs, d.metrics.JitterMs,
			100*d.metrics.Loss, d.metrics.SpeedKBs, 100*d.metrics.SpeedVar, d.streak.Hours())
	}
}
