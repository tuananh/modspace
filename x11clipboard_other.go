//go:build !linux || (!amd64 && !arm64)

package main

func readX11PNG() []byte        { return nil }
func validPNG(data []byte) bool { return false }
