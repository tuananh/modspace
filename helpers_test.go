package main

import "time"

func nowForTest() time.Time {
	return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
}

func names(entries []entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.name
	}
	return out
}
