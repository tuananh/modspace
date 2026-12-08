//go:build !linux || (!amd64 && !arm64)

package main

// iconThemeName is empty where the platform has no GTK icon theme.
func iconThemeName() string { return "" }
