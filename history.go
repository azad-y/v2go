package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"
)

const (
	historyFile = "history.json"
	// An entry not seen working for this long is forgotten.
	historyKeep = 7 * 24 * time.Hour
	// Only the latest results count towards uptime.
	historyRuns = 14
)

type record struct {
	Runs   []bool    `json:"runs"`            // oldest first
	Since  time.Time `json:"since,omitzero"`  // start of the current unbroken streak
	LastOK time.Time `json:"lastOk,omitzero"` // last run it worked
}

// history remembers, across runs, how reliably each server has worked. Keys
// are hashes so that the file does not repeat anyone's credentials.
type history map[string]*record

func historyKey(config string) string {
	sum := sha256.Sum256([]byte(parseCoreIdentity(config, protocolOf(config))))
	return hex.EncodeToString(sum[:8])
}

func loadHistory(path string) (history, error) {
	h := history{}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return h, nil
	}
	if err == nil {
		err = json.Unmarshal(data, &h)
	}
	if err != nil || h == nil {
		return history{}, err
	}
	return h, nil
}

// update records one run. Servers that never worked are not stored.
func (h history) update(tested []string, passed map[string]bool, now time.Time) {
	for _, config := range tested {
		key, ok := historyKey(config), passed[config]
		r := h[key]
		if r == nil {
			if !ok {
				continue
			}
			r = &record{}
			h[key] = r
		}
		r.Runs = append(r.Runs, ok)
		if len(r.Runs) > historyRuns {
			r.Runs = r.Runs[len(r.Runs)-historyRuns:]
		}
		if !ok {
			r.Since = time.Time{}
			continue
		}
		if r.Since.IsZero() {
			r.Since = now
		}
		r.LastOK = now
	}
	for key, r := range h {
		if r == nil || now.Sub(r.LastOK) > historyKeep {
			delete(h, key)
		}
	}
}

// uptime returns the share of recorded runs that worked and how long the
// current streak has lasted. A server seen once counts as half proven.
func (h history) uptime(config string, now time.Time) (float64, time.Duration) {
	r := h[historyKey(config)]
	if r == nil || len(r.Runs) == 0 {
		return 0, 0
	}
	ok := 0
	for _, v := range r.Runs {
		if v {
			ok++
		}
	}
	var streak time.Duration
	if !r.Since.IsZero() {
		streak = now.Sub(r.Since)
	}
	return float64(ok) / float64(len(r.Runs)+1), streak
}

func (h history) save(path string) error {
	data, err := json.Marshal(h)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
