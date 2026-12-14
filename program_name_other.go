//go:build !linux || (!amd64 && !arm64)

package main

// setProgramName is a no-op where GTK and GLib are not what names the
// windows.
func setProgramName(string) {}
