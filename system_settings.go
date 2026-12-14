package main

import (
	"os"
	"os/exec"
)

// systemSettingsCandidates returns the settings applications the detected
// desktop supplies, most specific first. A nil result means modspace has no
// settings application for the desktop, as on a tiling window manager: then
// System Settings is not offered at all rather than opening something
// unrelated.
func systemSettingsCandidates(desktop string) []string {
	switch desktop {
	case "gnome":
		return []string{"gnome-control-center"}
	case "budgie":
		return []string{"budgie-control-center", "gnome-control-center"}
	case "plasma":
		return []string{"systemsettings", "systemsettings5"}
	case "xfce":
		return []string{"xfce4-settings-manager"}
	case "cinnamon":
		return []string{"cinnamon-settings"}
	case "mate":
		return []string{"mate-control-center"}
	case "lxqt":
		return []string{"lxqt-config"}
	case "deepin":
		return []string{"dde-control-center", "deepin-control-center"}
	case "ukui":
		return []string{"ukui-control-center"}
	case "lxde":
		return []string{"lxappearance"}
	}
	return nil
}

// systemSettingsApp returns the first settings application of the desktop
// that is installed, or "" when none is.
func systemSettingsApp(desktop string, lookPath func(string) (string, error)) string {
	for _, name := range systemSettingsCandidates(desktop) {
		if _, err := lookPath(name); err == nil {
			return name
		}
	}
	return ""
}

// systemSettingsAvailable reports whether System Settings is offered: only
// when the detected desktop is one modspace knows a settings application
// for. A tiling window manager or unknown session has none.
func (l *launcher) systemSettingsAvailable() bool {
	return systemSettingsCandidates(l.power().Desktop) != nil
}

// systemSettingsText names what System Settings uses, for the Debug tab and
// the startup log.
func (l *launcher) systemSettingsText() string {
	desktop := l.power().Desktop
	if systemSettingsCandidates(desktop) == nil {
		return "not offered"
	}
	if name := systemSettingsApp(desktop, exec.LookPath); name != "" {
		return name
	}
	return "config folder"
}

// openSystemSettings opens the detected desktop's settings application, or
// the user's config folder where none of its applications is installed.
func (l *launcher) openSystemSettings() error {
	for _, name := range systemSettingsCandidates(l.power().Desktop) {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		cmd := exec.Command(path)
		if err := cmd.Start(); err != nil {
			continue
		}
		_ = cmd.Process.Release()
		return nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	return l.openPath(dir)
}
