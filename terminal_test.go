package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTerminalCandidatesUsesTerminalEnv(t *testing.T) {
	cmds := terminalCandidates(func(key string) string {
		if key == "TERMINAL" {
			return "  ghostty --working-directory /tmp  "
		}
		return ""
	})
	if len(cmds) == 0 || !reflect.DeepEqual(cmds[0], []string{"ghostty", "--working-directory", "/tmp"}) {
		t.Fatalf("first candidate = %v, want [ghostty --working-directory /tmp]", cmds[0])
	}
	known := map[string]bool{}
	for _, cmd := range cmds[1:] {
		known[strings.Join(cmd, " ")] = true
	}
	for _, name := range []string{
		"x-terminal-emulator", "ghostty", "foot", "alacritty", "kitty", "wezterm",
		"gnome-terminal", "konsole", "xfce4-terminal", "qterminal", "lxterminal",
		"terminator", "tilix", "urxvt", "st", "xterm", "guake", "yakuake",
	} {
		if !known[name] {
			t.Errorf("%s missing from the known terminal list", name)
		}
	}
}

func TestTerminalCandidatesIgnoresBlankTerminal(t *testing.T) {
	cmds := terminalCandidates(func(string) string { return "   " })
	if len(cmds) == 0 || !reflect.DeepEqual(cmds[0], []string{"x-terminal-emulator"}) {
		t.Fatalf("first candidate = %v, want [x-terminal-emulator]", cmds[0])
	}
}

func TestOpenTerminalUsesTerminalEnv(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "args")
	term := filepath.Join(dir, "custom-term")
	writeFakeTerminal(t, term, marker)
	t.Setenv("TERMINAL", term+" --server")
	if err := (&launcher{}).openTerminal(); err != nil {
		t.Fatalf("openTerminal: %v", err)
	}
	waitForFile(t, marker)
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	if strings.TrimSpace(string(got)) != "--server" {
		t.Fatalf("terminal args = %q, want --server", got)
	}
}

func TestOpenTerminalFallsBackToKnownTerminal(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	fake := filepath.Join(dir, "ghostty")
	writeFakeTerminal(t, fake, marker)
	t.Setenv("TERMINAL", filepath.Join(dir, "missing-terminal"))
	t.Setenv("PATH", dir)
	if err := (&launcher{}).openTerminal(); err != nil {
		t.Fatalf("openTerminal: %v", err)
	}
	waitForFile(t, marker)
}

func TestOpenTerminalFindsNone(t *testing.T) {
	t.Setenv("TERMINAL", "")
	t.Setenv("PATH", t.TempDir())
	if err := (&launcher{}).openTerminal(); err == nil {
		t.Fatal("openTerminal found a terminal in an empty directory")
	}
}

func writeFakeTerminal(t *testing.T, path, marker string) {
	t.Helper()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + marker + "'\n"
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s did not appear", path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
