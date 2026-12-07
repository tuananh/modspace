//go:build !linux || (!amd64 && !arm64)

package main

import "github.com/egoist/mygo"

// roundWindow is a no-op where the system rounds a frameless window itself.
func roundWindow(*mygo.Window, float32) {}

// windowDragHeld is false where the window manager handles the drag.
func windowDragHeld() bool { return false }

// pointerInWindow is false where the platform has no X11 pointer query.
func pointerInWindow(*mygo.Window) bool { return false }

// pointerButtonDown is false where the platform has no X11 pointer query.
func pointerButtonDown() bool { return false }

// windowPosition is unknown where the platform has no X11 pointer query.
func windowPosition(*mygo.Window) (int, int, bool) { return 0, 0, false }
