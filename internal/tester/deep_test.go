package tester

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestMeasureCountsFailuresAndSpeed(t *testing.T) {
	var pings atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/file" {
			w.Write(make([]byte, 64*1024))
			return
		}
		if pings.Add(1)%2 == 0 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	m := measure(context.Background(), srv.Client(), DeepConfig{
		PingURL:      srv.URL + "/ping",
		DownloadURLs: []string{"http://127.0.0.1:1/dead", srv.URL + "/file"},
		Duration:     200 * time.Millisecond,
		Interval:     50 * time.Millisecond,
		Downloads:    2,
		MaxBytes:     1 << 20,
		Timeout:      time.Second,
	})

	if m.Loss != 0.5 {
		t.Errorf("loss = %v, want 0.5", m.Loss)
	}
	if m.SpeedKBs <= 0 {
		t.Errorf("speed = %v", m.SpeedKBs)
	}
}

func TestSummarise(t *testing.T) {
	m := summarise([]int{100, 140, 120}, 4, []float64{100, 300})
	if m.PingMs != 120 || m.JitterMs != 30 || m.Loss != 0.25 || m.SpeedKBs != 200 || m.SpeedVar != 0.5 {
		t.Errorf("%+v", m)
	}
}
