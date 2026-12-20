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

func TestTerminalCommandFromQuery(t *testing.T) {
	cases := []struct {
		query string
		want  string
		ok    bool
	}{
		{">top", "top", true},
		{"  >top --delay 1  ", "top --delay 1", true},
		{">", "", true},
		{"> ", "", true},
		{"top", "", false},
		{"echo > file", "", false},
		{">>top", ">top", true},
	}
	for _, c := range cases {
		got, ok := terminalCommandFromQuery(c.query)
		if got != c.want || ok != c.ok {
			t.Errorf("terminalCommandFromQuery(%q) = %q, %v; want %q, %v", c.query, got, ok, c.want, c.ok)
		}
	}
}

func TestTerminalRunArgsUsesShellAndKeepsOpen(t *testing.T) {
	getenv := func(key string) string {
		if key == "SHELL" {
			return "/bin/zsh"
		}
		return ""
	}
	got := terminalRunArgs(getenv, "echo 'hi'")
	wantScript := shellQuote("/bin/zsh") + " -i -c " + shellQuote("echo 'hi'") + "; exec " + shellQuote("/bin/zsh")
	want := []string{"/bin/sh", "-c", wantScript}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("terminalRunArgs = %q, want %q", got, want)
	}
}

func TestTerminalRunArgsDefaultsToPosixShell(t *testing.T) {
	got := terminalRunArgs(func(string) string { return "" }, "top")
	wantScript := shellQuote("/bin/sh") + " -i -c " + shellQuote("top") + "; exec " + shellQuote("/bin/sh")
	if !reflect.DeepEqual(got, []string{"/bin/sh", "-c", wantScript}) {
		t.Fatalf("terminalRunArgs = %q", got)
	}
}

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"":          "''",
		"top":       "'top'",
		"echo 'hi'": `'echo '"'"'hi'"'"''`,
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTerminalCommandArgs(t *testing.T) {
	run := []string{"/bin/sh", "-c", "top"}
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{"kitty", []string{"kitty"}, append([]string{"kitty"}, run...)},
		{"kitty with options", []string{"kitty", "--single-instance"}, append([]string{"kitty", "--single-instance"}, run...)},
		{"foot", []string{"foot"}, append([]string{"foot"}, run...)},
		{"alacritty", []string{"alacritty"}, append(append([]string{"alacritty"}, "-e"), run...)},
		{"custom terminal", []string{"/opt/bin/myterm"}, append(append([]string{"/opt/bin/myterm"}, "-e"), run...)},
		{"gnome-terminal", []string{"gnome-terminal"}, append(append([]string{"gnome-terminal"}, "--"), run...)},
		{"xfce4-terminal", []string{"xfce4-terminal"}, append(append([]string{"xfce4-terminal"}, "-x"), run...)},
		{"terminator", []string{"terminator"}, append(append([]string{"terminator"}, "-x"), run...)},
		{"tilix", []string{"tilix"}, append(append([]string{"tilix"}, "-e"), run...)},
		{"qterminal", []string{"qterminal"}, append(append([]string{"qterminal"}, "-e"), run...)},
		{"lxterminal", []string{"lxterminal"}, append(append([]string{"lxterminal"}, "-e"), run...)},
		{"guake", []string{"guake"}, []string{"guake", "-e", shellJoin(run)}},
		{"wezterm", []string{"wezterm"}, append(append([]string{"wezterm", "start"}, "--"), run...)},
		{"wezterm already starting", []string{"wezterm", "start", "--always-new-process"}, append(append([]string{"wezterm", "start", "--always-new-process"}, "--"), run...)},
		{"yakuake", []string{"yakuake"}, nil},
	}
	for _, c := range cases {
		got := terminalCommandArgs(c.args, run)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: terminalCommandArgs(%q) = %q, want %q", c.name, c.args, got, c.want)
		}
	}
}

func TestTerminalCommandCandidatesRespectTerminalEnv(t *testing.T) {
	getenv := func(key string) string {
		switch key {
		case "TERMINAL":
			return "ghostty --working-directory /tmp"
		case "SHELL":
			return "/bin/bash"
		}
		return ""
	}
	cmds := terminalCommandCandidates(getenv, "top")
	run := terminalRunArgs(getenv, "top")
	want := append(append([]string{"ghostty", "--working-directory", "/tmp"}, "-e"), run...)
	if len(cmds) == 0 || !reflect.DeepEqual(cmds[0], want) {
		t.Fatalf("first candidate = %q, want %q", cmds[0], want)
	}
}

func TestOpenTerminalCommandUsesTerminalEnv(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "args")
	term := filepath.Join(dir, "custom-term")
	writeFakeTerminal(t, term, marker)
	t.Setenv("TERMINAL", term+" --server")
	t.Setenv("SHELL", "/bin/bash")
	if err := (&launcher{}).openTerminalCommand("echo hi"); err != nil {
		t.Fatalf("openTerminalCommand: %v", err)
	}
	waitForFile(t, marker)
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	run := terminalRunArgs(func(key string) string {
		if key == "SHELL" {
			return "/bin/bash"
		}
		return ""
	}, "echo hi")
	want := append(append([]string{"--server"}, "-e"), run...)
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("terminal args = %q, want %q", lines, want)
	}
}

func TestOpenTerminalCommandFallsBackToKnownTerminal(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "args")
	fake := filepath.Join(dir, "kitty")
	writeFakeTerminal(t, fake, marker)
	t.Setenv("TERMINAL", filepath.Join(dir, "missing-terminal"))
	t.Setenv("PATH", dir)
	t.Setenv("SHELL", "/bin/sh")
	if err := (&launcher{}).openTerminalCommand("top"); err != nil {
		t.Fatalf("openTerminalCommand: %v", err)
	}
	waitForFile(t, marker)
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	run := terminalRunArgs(func(key string) string {
		if key == "SHELL" {
			return "/bin/sh"
		}
		return ""
	}, "top")
	// kitty takes the command as positional arguments, so the fake
	// terminal's own name is argv[0] and the marker holds only the run argv.
	want := run
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("terminal args = %q, want %q", lines, want)
	}
}

func TestOpenTerminalCommandFindsNone(t *testing.T) {
	t.Setenv("TERMINAL", "")
	t.Setenv("PATH", t.TempDir())
	if err := (&launcher{}).openTerminalCommand("top"); err == nil {
		t.Fatal("openTerminalCommand found a terminal in an empty directory")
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
