package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

var fullDesktops = []string{
	"gnome", "kde", "plasma", "xfce", "cinnamon", "mate", "lxqt",
	"pantheon", "deepin", "budgie", "unity", "cosmic", "ukui",
}

func lockDesktopName() string {
	return strings.ToLower(strings.Join([]string{
		os.Getenv("XDG_CURRENT_DESKTOP"),
		os.Getenv("DESKTOP_SESSION"),
		os.Getenv("XDG_SESSION_DESKTOP"),
	}, " "))
}

func fullDesktop() bool {
	name := lockDesktopName()
	for _, desktop := range fullDesktops {
		if strings.Contains(name, desktop) {
			return true
		}
	}
	return false
}

func waylandSession() bool {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return true
	}
	return os.Getenv("XDG_SESSION_TYPE") == "wayland"
}

func hyprlandSession() bool {
	return os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" ||
		strings.Contains(lockDesktopName(), "hyprland")
}

func swaySession() bool {
	return os.Getenv("SWAYSOCK") != "" || strings.Contains(lockDesktopName(), "sway")
}

// processRunning reports whether a process with this executable/comm name is
// running. It reads /proc rather than depending on pgrep or procps.
func processRunning(name string) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "" || entry.Name()[0] < '0' || entry.Name()[0] > '9' {
			continue
		}
		dir := filepath.Join("/proc", entry.Name())
		if base := strings.TrimSpace(readFileString(filepath.Join(dir, "comm"))); base == name {
			return true
		}
		if cmdline := readFileString(filepath.Join(dir, "cmdline")); cmdline != "" {
			first := strings.SplitN(cmdline, "\x00", 2)[0]
			if filepath.Base(first) == name {
				return true
			}
		}
	}
	return false
}

func readFileString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

func hasLockHandler() bool {
	return processRunning("xss-lock") || processRunning("swayidle") || processRunning("hypridle")
}

func lockSessionID() string {
	return strings.TrimSpace(os.Getenv("XDG_SESSION_ID"))
}

func requestLogindLock() error {
	if !hasCommand("loginctl") {
		return errors.New("loginctl is not installed")
	}
	args := []string{"lock-session"}
	if id := lockSessionID(); id != "" {
		args = append(args, id)
	}
	out, err := exec.Command("loginctl", args...).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail == "" {
			return fmt.Errorf("loginctl lock-session: %w", err)
		}
		return fmt.Errorf("loginctl lock-session: %w: %s", err, detail)
	}
	return nil
}

// lockedHint returns the logind session's LockedHint and whether it could be
// read. Unknown is not treated as a failed lock.
func lockedHint() (locked, known bool) {
	if !hasCommand("loginctl") {
		return false, false
	}
	id := lockSessionID()
	if id == "" {
		return false, false
	}
	out, err := exec.Command("loginctl", "show-session", id, "-p", "LockedHint").Output()
	if err != nil {
		return false, false
	}
	line := strings.TrimSpace(string(out))
	if equalFoldPrefix(line, "LockedHint=") {
		value := strings.TrimSpace(strings.TrimPrefix(line, "LockedHint="))
		switch strings.ToLower(value) {
		case "yes", "true", "1":
			return true, true
		case "no", "false", "0":
			return false, true
		}
	}
	return false, false
}

func equalFoldPrefix(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	for i := range prefix {
		if unicode.ToLower(rune(s[i])) != unicode.ToLower(rune(prefix[i])) {
			return false
		}
	}
	return true
}

func waitForLock(timeout time.Duration) (locked, known bool) {
	deadline := time.Now().Add(timeout)
	for {
		locked, known = lockedHint()
		if locked || time.Now().After(deadline) {
			return locked, known
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func lockViaLogind() error {
	if err := requestLogindLock(); err != nil {
		return err
	}
	locked, known := waitForLock(time.Second)
	if locked {
		return nil
	}
	if known {
		return errors.New("the session did not report that it is locked")
	}
	return errors.New("lock was requested but could not be confirmed")
}

func directLockers() [][]string {
	if waylandSession() {
		switch {
		case hyprlandSession():
			return [][]string{{"hyprlock"}}
		case swaySession():
			return [][]string{{"swaylock"}}
		default:
			return [][]string{{"waylock"}, {"swaylock"}}
		}
	}
	candidates := [][]string{{"xsecurelock"}, {"i3lock"}, {"slock"}}
	if processRunning("xscreensaver") {
		candidates = append(candidates, []string{"xscreensaver-command", "-lock"})
	}
	return candidates
}

func startDirectLocker(args []string) error {
	if len(args) == 0 {
		return errors.New("empty locker command")
	}
	path, err := exec.LookPath(args[0])
	if err != nil {
		return err
	}
	cmd := exec.Command(path, args[1:]...)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s: %w", args[0], err)
		}
		return fmt.Errorf("%s exited before the screen locked", args[0])
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

func lockWithDirectLocker() error {
	var last error
	for _, args := range directLockers() {
		if err := startDirectLocker(args); err == nil {
			return nil
		} else {
			last = err
		}
	}
	if last != nil {
		return last
	}
	return errors.New("no screen locker was found")
}

// lockScreen prefers the desktop's own lock path for full desktops and known
// idle/lock handlers. Direct lockers are only used for tiling/unknown
// sessions, so a desktop is never overlaid with a foreign locker.
func (l *launcher) lockScreen() error {
	if fullDesktop() || hasLockHandler() {
		return lockViaLogind()
	}
	if err := lockWithDirectLocker(); err == nil {
		return nil
	}
	return lockViaLogind()
}
