//go:build !linux || (!amd64 && !arm64)

package main

import "time"

func waitForDisplay(time.Duration) error { return nil }
