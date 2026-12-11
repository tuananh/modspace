//go:build linux && (amd64 || arm64)

package main

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// waitForDisplay waits until the display named by the session environment
// actually accepts a connection. It prefers Wayland when the session says
// Wayland, otherwise X11.
func waitForDisplay(timeout time.Duration) error {
	if usingWayland() {
		return waitForWayland(timeout)
	}
	if os.Getenv("DISPLAY") == "" {
		return nil
	}
	deadline := time.Now().Add(timeout)
	announced := false
	for {
		if xDisplayReady() {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("X display %s did not become ready", os.Getenv("DISPLAY"))
		}
		if !announced {
			logf("waiting for X display %s", os.Getenv("DISPLAY"))
			announced = true
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func usingWayland() bool {
	if os.Getenv("WAYLAND_DISPLAY") == "" {
		return false
	}
	return os.Getenv("XDG_SESSION_TYPE") != "x11"
}

func waitForWayland(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	announced := false
	for {
		if waylandDisplayReady() {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("Wayland display %s did not become ready", os.Getenv("WAYLAND_DISPLAY"))
		}
		if !announced {
			logf("waiting for Wayland display %s", os.Getenv("WAYLAND_DISPLAY"))
			announced = true
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func waylandDisplayReady() bool {
	name := os.Getenv("WAYLAND_DISPLAY")
	if name == "" {
		return false
	}
	path := name
	if !filepath.IsAbs(path) {
		if runtimeDir := os.Getenv("XDG_RUNTIME_DIR"); runtimeDir != "" {
			path = filepath.Join(runtimeDir, name)
		}
	}
	conn, err := net.DialTimeout("unix", path, 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func xDisplayReady() bool {
	conn, err := xgb.NewConn()
	if err != nil {
		return false
	}
	defer conn.Close()
	if xproto.Setup(conn) == nil {
		return false
	}
	_, err = xproto.GetInputFocus(conn).Reply()
	return err == nil
}
