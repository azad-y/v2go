package main

import (
	"fmt"
	"io"

	"v2ray-config-aggregator/internal/converter"
	"v2ray-config-aggregator/internal/tester"
)

// printProtocolStats shows where each protocol's configs drop out: screened
// candidates, those the converter can turn into an xray outbound, those that
// carried traffic, and those that made the published list.
func printProtocolStats(w io.Writer, candidates []string, passed, published []tester.Result) {
	total := map[string]int{}
	convertible := map[string]int{}
	for _, c := range candidates {
		p := protocolOf(c)
		total[p]++
		if _, err := converter.ConvertLink(c); err == nil {
			convertible[p]++
		}
	}
	count := func(results []tester.Result) map[string]int {
		n := map[string]int{}
		for _, r := range results {
			n[protocolOf(r.Link)]++
		}
		return n
	}
	ok, out := count(passed), count(published)

	fmt.Fprintf(w, "%-8s %10s %12s %7s %10s\n", "protocol", "candidates", "convertible", "passed", "published")
	for _, p := range protocols {
		if total[p] == 0 {
			continue
		}
		fmt.Fprintf(w, "%-8s %10d %12d %7d %10d\n", p, total[p], convertible[p], ok[p], out[p])
	}
}
