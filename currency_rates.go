package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modspace/internal/calculator"
)

const calcRatesMaxAge = 12 * time.Hour

type calcRatesCache struct {
	UpdatedAt int64              `json:"updated_at"`
	Rates     map[string]float64 `json:"rates"`
}

type calcRatesResponse struct {
	Result             string             `json:"result"`
	TimeLastUpdateUnix int64              `json:"time_last_update_unix"`
	Rates              map[string]float64 `json:"rates"`
}

func calcRatesPath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "modspace", "currency-rates.json")
}

func readCalcRatesCache() (calcRatesCache, bool) {
	path := calcRatesPath()
	if path == "" {
		return calcRatesCache{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return calcRatesCache{}, false
	}
	var cache calcRatesCache
	if err := json.Unmarshal(data, &cache); err != nil || len(cache.Rates) == 0 || cache.UpdatedAt == 0 {
		return calcRatesCache{}, false
	}
	return cache, true
}

func writeCalcRatesCache(updatedAt int64, rates map[string]float64) {
	path := calcRatesPath()
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	data, err := json.Marshal(calcRatesCache{UpdatedAt: updatedAt, Rates: rates})
	if err != nil {
		return
	}
	_ = os.WriteFile(path, data, 0o600)
}

func fetchCalcRates() (calcRatesCache, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get("https://open.er-api.com/v6/latest/USD")
	if err != nil {
		return calcRatesCache{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return calcRatesCache{}, fmt.Errorf("currency rates: %s", resp.Status)
	}
	var data calcRatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return calcRatesCache{}, err
	}
	if data.Result != "success" || data.TimeLastUpdateUnix == 0 || len(data.Rates) == 0 {
		return calcRatesCache{}, fmt.Errorf("currency rates: unexpected response")
	}
	return calcRatesCache{UpdatedAt: data.TimeLastUpdateUnix, Rates: data.Rates}, nil
}

// refreshCalcRates loads the cached table immediately, then refreshes it in
// the background when it is stale. Network failure leaves the approximate
// bundled LineSolv rates in place.
func (l *launcher) refreshCalcRates() {
	cache, ok := readCalcRatesCache()
	if ok {
		l.extensionUpdate(func() { l.applyCalcRates(cache) })
		if time.Since(time.Unix(cache.UpdatedAt, 0)) < calcRatesMaxAge {
			return
		}
	}
	next, err := fetchCalcRates()
	if err != nil {
		return
	}
	writeCalcRatesCache(next.UpdatedAt, next.Rates)
	l.extensionUpdate(func() { l.applyCalcRates(next) })
}

func (l *launcher) applyCalcRates(cache calcRatesCache) {
	calculator.SetCurrencyRates(cache.Rates)
	l.calcRatesAt = time.Unix(cache.UpdatedAt, 0)
	l.calcRatesRev.Update(func(n int) int { return n + 1 })
	query := l.query.Peek()
	if strings.TrimSpace(query) == "" {
		return
	}
	l.evalInlineCalc(query)
}

func calcRateNote(updatedAt time.Time) string {
	if updatedAt.IsZero() {
		return "Approximate rates"
	}
	now := time.Now()
	if updatedAt.Year() == now.Year() && updatedAt.YearDay() == now.YearDay() {
		return "Updated today at " + updatedAt.Format("3:04 PM")
	}
	return "Updated " + updatedAt.Format("Jan 2 at 3:04 PM")
}
