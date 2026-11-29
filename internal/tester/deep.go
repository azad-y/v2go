package tester

import (
	"context"
	"io"
	"math"
	"net/http"
	"slices"
	"time"
)

// DeepConfig describes the repeated test run against a working config.
type DeepConfig struct {
	PingURL      string
	DownloadURLs []string // tried in order until one works
	Duration     time.Duration
	Interval     time.Duration // between pings
	Downloads    int           // spread evenly over Duration
	MaxBytes     int64         // read at most this much per download
	Timeout      time.Duration // per ping
}

// Metrics summarises one config over the whole deep test.
type Metrics struct {
	PingMs   int     // median successful ping
	JitterMs int     // mean change between consecutive pings
	Loss     float64 // share of pings that failed, 0..1
	SpeedKBs float64 // mean download speed, failed downloads counting as 0
	SpeedVar float64 // standard deviation of speed divided by its mean
}

// probe requests url once and reports how long the answer took.
func probe(ctx context.Context, client *http.Client, url string, timeout time.Duration) (int, bool) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, false
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return 0, false
	}
	return int(time.Since(start).Milliseconds()), true
}

// download returns the speed in KB/s of fetching up to max bytes. A transfer
// cut off by the time limit still counts for what arrived.
func download(ctx context.Context, client *http.Client, url string, max int64) (float64, bool) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, false
	}
	// The client's own timeout is tuned for pings; ctx limits this instead.
	slow := *client
	slow.Timeout = 0

	start := time.Now()
	resp, err := slow.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, max))
	if n == 0 {
		return 0, false
	}
	return float64(n) / 1024 / time.Since(start).Seconds(), true
}

func measure(ctx context.Context, client *http.Client, cfg DeepConfig) Metrics {
	speeds := make(chan []float64, 1)
	go func() {
		var got []float64
		every := cfg.Duration / time.Duration(max(cfg.Downloads, 1))
		start := time.Now()
		for i := 0; i < cfg.Downloads; i++ {
			if !sleep(ctx, time.Until(start.Add(time.Duration(i)*every))) {
				break
			}
			speed := 0.0
			for _, url := range cfg.DownloadURLs {
				if v, ok := download(ctx, client, url, cfg.MaxBytes); ok {
					speed = v
					break
				}
			}
			got = append(got, speed)
		}
		speeds <- got
	}()

	var pings []int
	total := max(int(cfg.Duration/cfg.Interval), 1)
	sent := 0
	start := time.Now()
	for i := 0; i < total; i++ {
		if !sleep(ctx, time.Until(start.Add(time.Duration(i)*cfg.Interval))) {
			break
		}
		sent++
		if ms, ok := probe(ctx, client, cfg.PingURL, cfg.Timeout); ok {
			pings = append(pings, ms)
		}
	}
	return summarise(pings, sent, <-speeds)
}

func sleep(ctx context.Context, d time.Duration) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case <-time.After(d):
		return true
	case <-ctx.Done():
		return false
	}
}

func summarise(pings []int, sent int, speeds []float64) Metrics {
	m := Metrics{Loss: 1}
	if sent > 0 {
		m.Loss = 1 - float64(len(pings))/float64(sent)
	}
	if len(pings) > 0 {
		diff := 0
		for i := 1; i < len(pings); i++ {
			diff += int(math.Abs(float64(pings[i] - pings[i-1])))
		}
		if len(pings) > 1 {
			m.JitterMs = diff / (len(pings) - 1)
		}
		sorted := slices.Clone(pings)
		slices.Sort(sorted)
		m.PingMs = sorted[len(sorted)/2]
	}
	if len(speeds) > 0 {
		var sum, squares float64
		for _, v := range speeds {
			sum += v
		}
		m.SpeedKBs = sum / float64(len(speeds))
		for _, v := range speeds {
			squares += (v - m.SpeedKBs) * (v - m.SpeedKBs)
		}
		if m.SpeedKBs > 0 {
			m.SpeedVar = math.Sqrt(squares/float64(len(speeds))) / m.SpeedKBs
		}
	}
	return m
}
