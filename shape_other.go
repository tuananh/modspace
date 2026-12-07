//go:build !linux || (!amd64 && !arm64)

package main

import "github.com/egoist/mygo"

// roundWindow is a no-op where the system rounds a frameless window itself.
func roundWindow(*mygo.Window, float32) {}
