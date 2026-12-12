package main

import "testing"

func TestShortcutCandidates(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	cfg := &config{Shortcut: "Super+Space"}
	if got := shortcutCandidates(cfg); len(got) != 1 || got[0] != "Super+Space" {
		t.Fatalf("wayland candidates = %v", got)
	}
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("XDG_SESSION_TYPE", "x11")
	got := shortcutCandidates(cfg)
	if len(got) < 4 || got[0] != "Super+Space" {
		t.Fatalf("x11 candidates = %v", got)
	}
}

func TestSettingsShortcutWarning(t *testing.T) {
	l, _, _ := testLauncher(t)
	l.shortcut = ""
	l.shortcutErr = "the desktop did not provide a global shortcut"
	tt := settingsTester(t, l)
	if err := tt.Click("General"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("No global shortcut was registered.") {
		t.Fatalf("shortcut warning missing: %v", tt.Texts())
	}
	if !tt.HasText("modspace --toggle") {
		t.Fatalf("toggle fallback missing: %v", tt.Texts())
	}
}
