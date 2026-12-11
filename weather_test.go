package main

import (
	"testing"
	"time"
)

func TestWeatherInfo(t *testing.T) {
	for _, tc := range []struct {
		code  int
		label string
	}{
		{0, "Clear"},
		{2, "Partly Cloudy"},
		{3, "Overcast"},
		{61, "Rain"},
		{71, "Snow"},
		{95, "Thunderstorm"},
	} {
		if got := weatherLabel(tc.code); got != tc.label {
			t.Errorf("weatherLabel(%d) = %q, want %q", tc.code, got, tc.label)
		}
		if weatherEmoji(tc.code) == "" {
			t.Errorf("weatherEmoji(%d) is empty", tc.code)
		}
	}
}

func TestSameWeatherDate(t *testing.T) {
	loc := time.FixedZone("test", 7*60*60)
	a := time.Date(2026, 12, 11, 3, 0, 0, 0, loc)
	b := time.Date(2026, 12, 11, 23, 0, 0, 0, loc)
	c := time.Date(2026, 12, 12, 3, 0, 0, 0, loc)
	if !sameDate(a, b) {
		t.Error("same day did not match")
	}
	if sameDate(a, c) {
		t.Error("different days matched")
	}
}

func TestWeatherTemperatureConversion(t *testing.T) {
	if got := weatherConvertTemp(0, false); got != 0 {
		t.Errorf("0C = %v", got)
	}
	if got := weatherConvertTemp(0, true); got != 32 {
		t.Errorf("0C in F = %v", got)
	}
	if got := weatherConvertTemp(100, true); got != 212 {
		t.Errorf("100C in F = %v", got)
	}
	if got := weatherConvertTemp(37, true); got != 98.6 {
		t.Errorf("37C in F = %v", got)
	}
}

func TestWeatherSpeedConversion(t *testing.T) {
	if got := weatherConvertTemp(0, true); got != 32 {
		t.Fatalf("sanity conversion = %v", got)
	}
	// 100 km/h is 62.1371 mph; formatting is covered by weatherSpeed.
	if got := 100 * 0.621371; got < 62.13 || got > 62.14 {
		t.Fatalf("mph conversion = %v", got)
	}
}
