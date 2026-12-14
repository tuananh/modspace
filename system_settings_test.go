package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSystemSettingsCandidates(t *testing.T) {
	for _, tc := range []struct {
		desktop string
		want    []string
	}{
		{"gnome", []string{"gnome-control-center"}},
		{"budgie", []string{"budgie-control-center", "gnome-control-center"}},
		{"plasma", []string{"systemsettings", "systemsettings5"}},
		{"xfce", []string{"xfce4-settings-manager"}},
		{"cinnamon", []string{"cinnamon-settings"}},
		{"mate", []string{"mate-control-center"}},
		{"lxqt", []string{"lxqt-config"}},
		{"deepin", []string{"dde-control-center", "deepin-control-center"}},
		{"ukui", []string{"ukui-control-center"}},
		{"lxde", []string{"lxappearance"}},
		{"i3", nil},
		{"sway", nil},
		{"hyprland", nil},
		{"", nil},
	} {
		if got := systemSettingsCandidates(tc.desktop); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("systemSettingsCandidates(%q) = %v, want %v", tc.desktop, got, tc.want)
		}
	}
}

func TestSystemSettingsApp(t *testing.T) {
	installed := func(names ...string) func(string) (string, error) {
		set := make(map[string]bool, len(names))
		for _, name := range names {
			set[name] = true
		}
		return func(name string) (string, error) {
			if set[name] {
				return "/usr/bin/" + name, nil
			}
			return "", os.ErrNotExist
		}
	}
	for _, tc := range []struct {
		name    string
		desktop string
		have    []string
		want    string
	}{
		{"budgie prefers its own", "budgie", []string{"budgie-control-center", "gnome-control-center"}, "budgie-control-center"},
		{"budgie falls back to GNOME", "budgie", []string{"gnome-control-center"}, "gnome-control-center"},
		{"gnome ignores XFCE", "gnome", []string{"xfce4-settings-manager"}, ""},
		{"plasma prefers systemsettings", "plasma", []string{"systemsettings", "systemsettings5"}, "systemsettings"},
		{"plasma 5 fallback", "plasma", []string{"systemsettings5"}, "systemsettings5"},
		{"deepin falls back to the old name", "deepin", []string{"deepin-control-center"}, "deepin-control-center"},
		{"lxde uses lxappearance", "lxde", []string{"lxappearance"}, "lxappearance"},
		{"i3 has nothing", "i3", []string{"gnome-control-center", "xfce4-settings-manager"}, ""},
	} {
		if got := systemSettingsApp(tc.desktop, installed(tc.have...)); got != tc.want {
			t.Errorf("%s: systemSettingsApp(%q) = %q, want %q", tc.name, tc.desktop, got, tc.want)
		}
	}
}

func TestSystemSettingsAvailability(t *testing.T) {
	for _, tc := range []struct {
		desktop string
		want    bool
	}{
		{"gnome", true}, {"budgie", true}, {"plasma", true}, {"xfce", true},
		{"cinnamon", true}, {"mate", true}, {"lxqt", true}, {"deepin", true},
		{"ukui", true}, {"lxde", true},
		{"i3", false}, {"sway", false}, {"hyprland", false}, {"", false},
	} {
		l := &launcher{powerDetectFn: func() powerStack { return powerStack{Desktop: tc.desktop} }}
		if got := l.systemSettingsAvailable(); got != tc.want {
			t.Errorf("%q: System Settings offered = %v, want %v", tc.desktop, got, tc.want)
		}
	}
}

func TestSystemSettingsText(t *testing.T) {
	for _, tc := range []struct {
		name    string
		desktop string
		install bool
		want    string
	}{
		{"tiling window manager", "i3", false, "not offered"},
		{"installed control center", "gnome", true, "gnome-control-center"},
		{"missing control center", "gnome", false, "config folder"},
		{"lxde without lxappearance", "lxde", false, "config folder"},
	} {
		dir := t.TempDir()
		if tc.install {
			writeFakeCommand(t, dir, "gnome-control-center", "exit 0")
		}
		t.Setenv("PATH", dir)
		l := &launcher{powerDetectFn: func() powerStack { return powerStack{Desktop: tc.desktop} }}
		if got := l.systemSettingsText(); got != tc.want {
			t.Errorf("%s: systemSettingsText() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestOpenSystemSettingsStartsDesktopApp(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "ran")
	writeFakeCommand(t, dir, "budgie-control-center", "echo ran > '"+marker+"'")
	t.Setenv("PATH", dir)
	l := &launcher{powerDetectFn: func() powerStack { return powerStack{Desktop: "budgie"} }}
	l.openPath = func(path string) error {
		t.Fatalf("opened %q instead of the settings application", path)
		return nil
	}
	if err := l.openSystemSettings(); err != nil {
		t.Fatalf("openSystemSettings: %v", err)
	}
	waitForFile(t, marker)
}

func TestOpenSystemSettingsFallsBackToConfigDir(t *testing.T) {
	for _, desktop := range []string{"gnome", "lxde", "i3", ""} {
		t.Setenv("PATH", t.TempDir())
		l := &launcher{powerDetectFn: func() powerStack { return powerStack{Desktop: desktop} }}
		var opened string
		l.openPath = func(path string) error {
			opened = path
			return nil
		}
		if err := l.openSystemSettings(); err != nil {
			t.Fatalf("%q: openSystemSettings: %v", desktop, err)
		}
		want, err := os.UserConfigDir()
		if err != nil {
			t.Skipf("no config dir: %v", err)
		}
		if opened != want {
			t.Errorf("%q: opened %q, want the config folder %q", desktop, opened, want)
		}
	}
}

func TestAvailableEntries(t *testing.T) {
	all := []entry{
		{id: "always"},
		{id: "on", available: func() bool { return true }},
		{id: "off", available: func() bool { return false }},
	}
	var ids []string
	for _, e := range availableEntries(all) {
		ids = append(ids, e.id)
	}
	if want := []string{"always", "on"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("availableEntries kept %v, want %v", ids, want)
	}
}

func TestSystemSettingsCommandFollowsDesktop(t *testing.T) {
	for _, tc := range []struct {
		desktop string
		want    bool
	}{
		{"i3", false}, {"sway", false}, {"hyprland", false}, {"", false},
		{"gnome", true}, {"plasma", true}, {"lxde", true},
	} {
		_, _, tt := testLauncherWithDesktop(t, tc.desktop)
		tt.Type("system settings")
		if got := tt.HasText("System Settings"); got != tc.want {
			t.Errorf("%q: System Settings offered = %v, want %v", tc.desktop, got, tc.want)
		}
	}
}
