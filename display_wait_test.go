package main

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWaitForXDisplaySkipsWithoutDisplay(t *testing.T) {
	t.Setenv("DISPLAY", "")
	if err := waitForDisplay(time.Second); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("DISPLAY") != "" {
		t.Fatal("test env did not clear DISPLAY")
	}
}

func TestWaylandSocketReadiness(t *testing.T) {
	dir := t.TempDir()
	socket := filepath.Join(dir, "wayland-test")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	t.Setenv("WAYLAND_DISPLAY", "wayland-test")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	if err := waitForDisplay(time.Second); err != nil {
		t.Fatal(err)
	}
}
