package main

import "testing"

func TestLockFullDesktopDetection(t *testing.T) {
	for _, tc := range []struct {
		current, session string
		want             bool
	}{
		{"GNOME", "gnome", true},
		{"KDE", "plasma", true},
		{"XFCE", "xfce", true},
		{"sway", "sway", false},
		{"i3", "i3", false},
		{"", "", false},
	} {
		t.Setenv("XDG_CURRENT_DESKTOP", tc.current)
		t.Setenv("DESKTOP_SESSION", tc.session)
		t.Setenv("XDG_SESSION_DESKTOP", "")
		if got := fullDesktop(); got != tc.want {
			t.Errorf("fullDesktop(%q, %q) = %v, want %v", tc.current, tc.session, got, tc.want)
		}
	}
}

func TestLockDirectLockerSelection(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	t.Setenv("XDG_SESSION_TYPE", "wayland")
	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "hypr")
	t.Setenv("SWAYSOCK", "")
	if got := directLockers(); len(got) != 1 || got[0][0] != "hyprlock" {
		t.Fatalf("hyprland lockers = %v", got)
	}

	t.Setenv("HYPRLAND_INSTANCE_SIGNATURE", "")
	t.Setenv("SWAYSOCK", "/run/user/1000/sway-ipc.sock")
	if got := directLockers(); len(got) != 1 || got[0][0] != "swaylock" {
		t.Fatalf("sway lockers = %v", got)
	}
}
