package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func fakePowerDetect(comm string, files []string, env map[string]string, sessions string, sessionsOK bool, uid int) powerDetect {
	exists := map[string]bool{}
	for _, f := range files {
		exists[f] = true
	}
	return powerDetect{
		initComm: func() string { return comm },
		exists:   func(p string) bool { return exists[p] },
		getenv: func(key string) string {
			if env == nil {
				return ""
			}
			return env[key]
		},
		sessions: func() (string, bool) { return sessions, sessionsOK },
		uid:      func() int { return uid },
	}
}

func TestDetectInit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		comm  string
		files []string
		want  string
	}{
		{"systemd", "systemd", nil, "systemd"},
		{"openrc init", "openrc-init", nil, "openrc"},
		{"runit init", "runit", nil, "runit"},
		{"dinit init", "dinit", nil, "dinit"},
		{"s6 init", "s6-svscan", nil, "s6"},
		{"busybox init running openrc", "init", []string{"/run/openrc"}, "openrc"},
		{"busybox init running runit", "init", []string{"/etc/runit"}, "runit"},
		{"sysvinit", "init", nil, "sysvinit"},
		{"busybox", "busybox", nil, "sysvinit"},
		{"systemd marker without a known comm", "", []string{"/run/systemd/system"}, "systemd"},
		{"s6 marker", "init", []string{"/run/s6"}, "s6"},
		{"dinit marker", "init", []string{"/run/dinit"}, "dinit"},
		{"unknown init process", "weird-init", nil, "unknown"},
		{"no comm and no markers", "", nil, "unknown"},
	} {
		got := detectInit(fakePowerDetect(tc.comm, tc.files, nil, "", false, 0))
		if got != tc.want {
			t.Errorf("%s: detectInit = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDetectDesktop(t *testing.T) {
	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"XDG_CURRENT_DESKTOP": "i3"}, "i3"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "Sway"}, "sway"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "Hyprland"}, "hyprland"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "KDE"}, "plasma"},
		{map[string]string{"DESKTOP_SESSION": "plasma"}, "plasma"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "Budgie:GNOME"}, "budgie"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "X-Cinnamon"}, "cinnamon"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "MATE"}, "mate"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "XFCE"}, "xfce"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "LXQt"}, "lxqt"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "Deepin"}, "deepin"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "DDE"}, "deepin"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "UKUI"}, "ukui"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "LXDE"}, "lxde"},
		{map[string]string{"XDG_CURRENT_DESKTOP": "GNOME"}, "gnome"},
		{map[string]string{"XDG_SESSION_DESKTOP": "gnome"}, "gnome"},
		{map[string]string{}, ""},
		{nil, ""},
	} {
		got := detectDesktop(func(k string) string { return tc.env[k] })
		if got != tc.want {
			t.Errorf("detectDesktop(%v) = %q, want %q", tc.env, got, tc.want)
		}
	}
}

const sampleSessions = ` 1 1000 anh -     2158 manager - no -
 3 1000 anh seat0 4029 user    - no -
 4 1001 bob seat0 5000 user    - no -
`

func TestParseLoginSession(t *testing.T) {
	for _, tc := range []struct {
		name string
		out  string
		uid  int
		want string
	}{
		{"seat session of the user", sampleSessions, 1000, "3"},
		{"another user", sampleSessions, 1001, "4"},
		{"no session for the uid", sampleSessions, 1002, ""},
		{"seatless sessions skipped", " 1 1000 anh - 2000 manager - no -\n 2 1000 anh - 2001 user - no -\n", 1000, ""},
		{"user class preferred", " 5 1000 anh seat0 4000 manager - no -\n 6 1000 anh seat0 4001 user - no -\n", 1000, "6"},
		{"old four column format", " 7 1000 anh seat0\n", 1000, "7"},
		{"malformed rows skipped", "garbage\n 9 abc anh seat0 1 user - no -\n 10 1000\n", 1000, ""},
		{"empty", "", 1000, ""},
	} {
		if got := parseLoginSession(tc.out, tc.uid); got != tc.want {
			t.Errorf("%s: parseLoginSession = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDetectPower(t *testing.T) {
	for _, tc := range []struct {
		name     string
		comm     string
		files    []string
		env      map[string]string
		sessions string
		ok       bool
		uid      int
		want     powerStack
	}{
		{
			name: "systemd with logind, i3 session", comm: "systemd",
			files: []string{"/run/systemd/system"}, env: map[string]string{"XDG_CURRENT_DESKTOP": "i3"},
			sessions: sampleSessions, ok: true, uid: 1000,
			want: powerStack{Init: "systemd", Login: "systemd-logind", Desktop: "i3", Session: "3"},
		},
		{
			name: "openrc with elogind and LXQt", comm: "init",
			files: []string{"/run/openrc", "/run/elogind"}, env: map[string]string{"XDG_CURRENT_DESKTOP": "LXQt"},
			sessions: sampleSessions, ok: true, uid: 1000,
			want: powerStack{Init: "openrc", Login: "elogind", Desktop: "lxqt", Session: "3"},
		},
		{
			name: "openrc with an unlabelled login1", comm: "init",
			files: []string{"/run/openrc"}, env: nil,
			sessions: sampleSessions, ok: true, uid: 1000,
			want: powerStack{Init: "openrc", Login: "login1", Session: "3"},
		},
		{
			name: "elogind only through its marker", comm: "runit",
			files: []string{"/run/elogind"}, env: nil,
			sessions: sampleSessions, ok: true, uid: 1000,
			want: powerStack{Init: "runit", Login: "elogind", Session: "3"},
		},
		{
			name: "openrc without a login manager", comm: "init",
			files: []string{"/run/openrc"}, env: nil,
			ok: false, uid: 1000,
			want: powerStack{Init: "openrc"},
		},
		{
			name: "session id from the environment wins", comm: "systemd",
			files: []string{"/run/systemd/system"}, env: map[string]string{"XDG_SESSION_ID": "42"},
			sessions: sampleSessions, ok: true, uid: 1000,
			want: powerStack{Init: "systemd", Login: "systemd-logind", Session: "42"},
		},
		{
			name: "login manager but no seat session", comm: "systemd",
			files:    []string{"/run/systemd/system"},
			sessions: " 1 1000 anh - 2158 manager - no -\n", ok: true, uid: 1000,
			want: powerStack{Init: "systemd", Login: "systemd-logind"},
		},
		{
			name: "systemd without logind", comm: "systemd",
			files: []string{"/run/systemd/system"}, env: map[string]string{"XDG_SESSION_ID": "42"},
			ok: false, uid: 1000,
			want: powerStack{Init: "systemd"},
		},
	} {
		got := detectPower(fakePowerDetect(tc.comm, tc.files, tc.env, tc.sessions, tc.ok, tc.uid))
		if got != tc.want {
			t.Errorf("%s: detectPower = %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestPowerStackDescribe(t *testing.T) {
	for _, tc := range []struct {
		stack powerStack
		want  string
	}{
		{powerStack{Init: "systemd", Login: "systemd-logind", Desktop: "i3"}, "systemd · systemd-logind · i3"},
		{powerStack{Init: "openrc", Login: "elogind", Desktop: "lxqt"}, "OpenRC · elogind · LXQt"},
		{powerStack{Init: "runit"}, "runit · no login manager · unknown desktop"},
		{powerStack{Init: "sysvinit", Desktop: "xfce"}, "sysvinit · no login manager · XFCE"},
		{powerStack{Init: "unknown", Desktop: "plasma"}, "unknown init · no login manager · KDE Plasma"},
		{powerStack{}, "unknown init · no login manager · unknown desktop"},
	} {
		if got := tc.stack.describe(); got != tc.want {
			t.Errorf("describe(%+v) = %q, want %q", tc.stack, got, tc.want)
		}
	}
}

func TestPowerKinds(t *testing.T) {
	for _, tc := range []struct {
		kind powerKind
		verb string
		logi string
	}{
		{powerOffKind, "shut down", "poweroff"},
		{powerRestartKind, "restart", "reboot"},
		{powerSuspendKind, "suspend", "suspend"},
	} {
		if got := tc.kind.verb(); got != tc.verb {
			t.Errorf("powerKind(%d).verb() = %q, want %q", tc.kind, got, tc.verb)
		}
		if got := tc.kind.logindVerb(); got != tc.logi {
			t.Errorf("powerKind(%d).logindVerb() = %q, want %q", tc.kind, got, tc.logi)
		}
	}
}

// commandStrings renders candidates as [source, args...] rows.
func commandStrings(cmds []powerCommand) [][]string {
	out := make([][]string, 0, len(cmds))
	for _, c := range cmds {
		out = append(out, append([]string{c.Source}, c.Args...))
	}
	return out
}

func TestPowerCandidates(t *testing.T) {
	systemdLogind := powerStack{Init: "systemd", Login: "systemd-logind"}
	systemd := powerStack{Init: "systemd"}
	openrcElogind := powerStack{Init: "openrc", Login: "elogind"}
	openrc := powerStack{Init: "openrc"}
	runitLogin1 := powerStack{Init: "runit", Login: "login1"}
	runit := powerStack{Init: "runit"}
	sysvinit := powerStack{Init: "sysvinit"}
	for _, tc := range []struct {
		name  string
		kind  powerKind
		stack powerStack
		want  [][]string
	}{
		{
			name: "systemd logind shutdown", kind: powerOffKind, stack: systemdLogind,
			want: [][]string{
				{"systemd-logind", "loginctl", "poweroff"},
				{"systemd", "systemctl", "poweroff"},
			},
		},
		{
			name: "systemd logind restart", kind: powerRestartKind, stack: systemdLogind,
			want: [][]string{
				{"systemd-logind", "loginctl", "reboot"},
				{"systemd", "systemctl", "reboot"},
			},
		},
		{
			name: "systemd logind suspend", kind: powerSuspendKind, stack: systemdLogind,
			want: [][]string{
				{"systemd-logind", "loginctl", "suspend"},
				{"systemd", "systemctl", "suspend"},
				{"pm-utils", "pm-suspend"},
			},
		},
		{
			name: "systemd without logind", kind: powerOffKind, stack: systemd,
			want: [][]string{{"systemd", "systemctl", "poweroff"}},
		},
		{
			name: "openrc with elogind shutdown", kind: powerOffKind, stack: openrcElogind,
			want: [][]string{
				{"elogind", "loginctl", "poweroff"},
				{"OpenRC", "openrc-shutdown", "--poweroff", "now"},
				{"init", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
		{
			name: "openrc with elogind restart", kind: powerRestartKind, stack: openrcElogind,
			want: [][]string{
				{"elogind", "loginctl", "reboot"},
				{"OpenRC", "openrc-shutdown", "--reboot", "now"},
				{"init", "shutdown", "-r", "now"},
				{"init", "reboot"},
			},
		},
		{
			name: "openrc with elogind suspend", kind: powerSuspendKind, stack: openrcElogind,
			want: [][]string{
				{"elogind", "loginctl", "suspend"},
				{"pm-utils", "pm-suspend"},
			},
		},
		{
			name: "openrc shutdown", kind: powerOffKind, stack: openrc,
			want: [][]string{
				{"OpenRC", "openrc-shutdown", "--poweroff", "now"},
				{"init", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
		{
			name: "openrc suspend has only pm-utils", kind: powerSuspendKind, stack: openrc,
			want: [][]string{{"pm-utils", "pm-suspend"}},
		},
		{
			name: "runit shutdown with login1", kind: powerOffKind, stack: runitLogin1,
			want: [][]string{
				{"login1", "loginctl", "poweroff"},
				{"runit", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
		{
			name: "runit restart", kind: powerRestartKind, stack: runit,
			want: [][]string{
				{"runit", "shutdown", "-r", "now"},
				{"init", "reboot"},
			},
		},
		{
			name: "runit suspend tries zzz", kind: powerSuspendKind, stack: runit,
			want: [][]string{
				{"runit", "zzz"},
				{"pm-utils", "pm-suspend"},
			},
		},
		{
			name: "sysvinit shutdown", kind: powerOffKind, stack: sysvinit,
			want: [][]string{
				{"init", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
		{
			name: "sysvinit restart", kind: powerRestartKind, stack: sysvinit,
			want: [][]string{
				{"init", "shutdown", "-r", "now"},
				{"init", "reboot"},
			},
		},
		{
			name: "sysvinit suspend", kind: powerSuspendKind, stack: sysvinit,
			want: [][]string{{"pm-utils", "pm-suspend"}},
		},
		{
			name: "unknown init shutdown", kind: powerOffKind, stack: powerStack{Init: "unknown"},
			want: [][]string{
				{"init", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
		{
			name: "s6 shutdown", kind: powerOffKind, stack: powerStack{Init: "s6"},
			want: [][]string{
				{"init", "shutdown", "-P", "now"},
				{"init", "poweroff"},
			},
		},
	} {
		if got := commandStrings(powerCandidates(tc.stack, tc.kind)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: candidates = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestPowerCandidatesStayOnTheDetectedStack guards against a stack reaching
// for another init's tools.
func TestPowerCandidatesStayOnTheDetectedStack(t *testing.T) {
	notAllowed := map[string][]string{
		"systemd":  {"openrc-shutdown", "zzz", "shutdown", "poweroff", "reboot"},
		"openrc":   {"systemctl", "zzz"},
		"runit":    {"systemctl", "openrc-shutdown"},
		"sysvinit": {"systemctl", "openrc-shutdown", "zzz"},
		"unknown":  {"systemctl", "openrc-shutdown", "zzz"},
	}
	for init, banned := range notAllowed {
		for _, kind := range []powerKind{powerOffKind, powerRestartKind, powerSuspendKind} {
			for _, c := range powerCandidates(powerStack{Init: init, Login: "login1"}, kind) {
				for _, program := range banned {
					if c.Args[0] == program {
						t.Errorf("%s/%v uses %s from another stack: %v", init, kind, program, c.Args)
					}
				}
			}
		}
	}
}

func TestLogoutCandidates(t *testing.T) {
	withLogin := powerStack{Login: "systemd-logind", Session: "3"}
	noSession := powerStack{Login: "systemd-logind"}
	for _, tc := range []struct {
		name  string
		stack powerStack
		want  [][]string
	}{
		{
			name: "i3", stack: func() powerStack { s := withLogin; s.Desktop = "i3"; return s }(),
			want: [][]string{
				{"i3", "i3-msg", "exit"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "sway", stack: func() powerStack { s := withLogin; s.Desktop = "sway"; return s }(),
			want: [][]string{
				{"sway", "swaymsg", "exit"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "hyprland", stack: func() powerStack { s := withLogin; s.Desktop = "hyprland"; return s }(),
			want: [][]string{
				{"Hyprland", "hyprctl", "dispatch", "exit"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "plasma", stack: func() powerStack { s := withLogin; s.Desktop = "plasma"; return s }(),
			want: [][]string{
				{"KDE Plasma", "qdbus6", "org.kde.Shutdown", "/Shutdown", "org.kde.Shutdown.logout"},
				{"KDE Plasma", "qdbus", "org.kde.Shutdown", "/Shutdown", "org.kde.Shutdown.logout"},
				{"KDE Plasma", "qdbus6", "org.kde.ksmserver", "/KSMServer", "logout", "0", "0", "0"},
				{"KDE Plasma", "qdbus", "org.kde.ksmserver", "/KSMServer", "logout", "0", "0", "0"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "gnome", stack: func() powerStack { s := withLogin; s.Desktop = "gnome"; return s }(),
			want: [][]string{
				{"GNOME", "gnome-session-quit", "--logout", "--no-prompt"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "budgie uses gnome-session-quit", stack: func() powerStack { s := withLogin; s.Desktop = "budgie"; return s }(),
			want: [][]string{
				{"GNOME", "gnome-session-quit", "--logout", "--no-prompt"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "xfce", stack: func() powerStack { s := withLogin; s.Desktop = "xfce"; return s }(),
			want: [][]string{
				{"XFCE", "xfce4-session-logout", "--logout"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "cinnamon", stack: func() powerStack { s := withLogin; s.Desktop = "cinnamon"; return s }(),
			want: [][]string{
				{"Cinnamon", "cinnamon-session-quit", "--logout", "--no-prompt"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "mate", stack: func() powerStack { s := withLogin; s.Desktop = "mate"; return s }(),
			want: [][]string{
				{"MATE", "mate-session-save", "--logout"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "lxqt", stack: func() powerStack { s := withLogin; s.Desktop = "lxqt"; return s }(),
			want: [][]string{
				{"LXQt", "lxqt-leave", "--logout"},
				{"systemd-logind", "loginctl", "terminate-session", "3"},
			},
		},
		{
			name: "unknown desktop falls back to login1", stack: withLogin,
			want: [][]string{{"systemd-logind", "loginctl", "terminate-session", "3"}},
		},
		{
			name: "no login1 and no desktop", stack: powerStack{},
			want: nil,
		},
		{
			name: "desktop without a session id", stack: func() powerStack { s := noSession; s.Desktop = "i3"; return s }(),
			want: [][]string{{"i3", "i3-msg", "exit"}},
		},
	} {
		got := commandStrings(logoutCandidates(tc.stack, tc.stack.Session))
		if !reflect.DeepEqual(got, tc.want) && !(len(got) == 0 && len(tc.want) == 0) {
			t.Errorf("%s: logout candidates = %v, want %v", tc.name, got, tc.want)
		}
		for _, c := range logoutCandidates(tc.stack, tc.stack.Session) {
			for _, arg := range c.Args {
				if arg == "terminate-user" {
					t.Errorf("%s: logout must never terminate every process of the user: %v", tc.name, c.Args)
				}
			}
		}
	}
}

// writeFakeCommand writes an executable shell script into dir.
func writeFakeCommand(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func readTrim(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return strings.Join(strings.Fields(string(data)), " ")
}

func TestRunPowerUsesFirstDetectedCommand(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	writeFakeCommand(t, dir, "loginctl", `printf '%s\n' "$@" > '`+args+`'`)
	t.Setenv("PATH", dir)
	stack := powerStack{Init: "systemd", Login: "systemd-logind"}
	if err := runPower(stack, powerOffKind); err != nil {
		t.Fatalf("runPower: %v", err)
	}
	if got := readTrim(t, args); got != "poweroff" {
		t.Fatalf("loginctl args = %q, want poweroff", got)
	}
}

func TestRunPowerFallsBackAfterFailure(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first")
	second := filepath.Join(dir, "second")
	writeFakeCommand(t, dir, "loginctl", ": > '"+first+"'\necho 'Access denied' >&2\nexit 1")
	writeFakeCommand(t, dir, "systemctl", "printf '%s\\n' \"$@\" > '"+second+"'")
	t.Setenv("PATH", dir)
	stack := powerStack{Init: "systemd", Login: "systemd-logind"}
	if err := runPower(stack, powerOffKind); err != nil {
		t.Fatalf("runPower: %v", err)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("the first candidate did not run: %v", err)
	}
	if got := readTrim(t, second); got != "poweroff" {
		t.Fatalf("fallback args = %q, want poweroff", got)
	}
}

func TestRunPowerReportsEveryFailure(t *testing.T) {
	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "echo 'Access denied' >&2\nexit 1")
	writeFakeCommand(t, dir, "systemctl", "echo 'no bus' >&2\nexit 1")
	t.Setenv("PATH", dir)
	stack := powerStack{Init: "systemd", Login: "systemd-logind"}
	err := runPower(stack, powerOffKind)
	if err == nil {
		t.Fatal("runPower succeeded although both candidates failed")
	}
	for _, want := range []string{"Access denied", "no bus", "detected: systemd · systemd-logind · unknown desktop"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestRunPowerReportsMissingCommandOutput(t *testing.T) {
	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "exit 3")
	t.Setenv("PATH", dir)
	err := runPower(powerStack{Init: "systemd", Login: "systemd-logind"}, powerOffKind)
	if err == nil || !strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("error = %v, want the exit status", err)
	}
}

func TestRunPowerNoMethodFound(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := runPower(powerStack{Init: "sysvinit"}, powerSuspendKind)
	if err == nil {
		t.Fatal("runPower found a suspend method in an empty PATH")
	}
	for _, want := range []string{"no way to suspend was found", "detected: sysvinit"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestRunPowerStillRunningCountsAsSuccess(t *testing.T) {
	old := powerVerifyWait
	powerVerifyWait = 50 * time.Millisecond
	t.Cleanup(func() { powerVerifyWait = old })

	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "/bin/sleep 0.4")
	t.Setenv("PATH", dir)
	stack := powerStack{Init: "systemd", Login: "systemd-logind"}
	start := time.Now()
	if err := runPower(stack, powerSuspendKind); err != nil {
		t.Fatalf("runPower: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("runPower waited %v for a command still running", elapsed)
	}
}

func TestRunPowerSkipsMissingAndUsesTheNext(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	writeFakeCommand(t, dir, "openrc-shutdown", `printf '%s\n' "$@" > '`+args+`'`)
	t.Setenv("PATH", dir)
	stack := powerStack{Init: "openrc", Login: "elogind"}
	if err := runPower(stack, powerRestartKind); err != nil {
		t.Fatalf("runPower: %v", err)
	}
	if got := readTrim(t, args); got != "--reboot now" {
		t.Fatalf("openrc-shutdown args = %q, want --reboot now", got)
	}
}

func TestPowerAndLogoutMethodText(t *testing.T) {
	stack := powerStack{Init: "systemd", Login: "systemd-logind", Desktop: "i3", Session: "3"}

	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "exit 0")
	writeFakeCommand(t, dir, "systemctl", "exit 0")
	writeFakeCommand(t, dir, "i3-msg", "exit 0")
	t.Setenv("PATH", dir)
	if got := powerMethodText(stack, powerOffKind); got != "systemd-logind via loginctl" {
		t.Errorf("powerMethodText = %q", got)
	}
	if got := logoutMethodText(stack); got != "i3 via i3-msg" {
		t.Errorf("logoutMethodText = %q", got)
	}

	// Without loginctl the init's own tool is named.
	only := t.TempDir()
	writeFakeCommand(t, only, "systemctl", "exit 0")
	writeFakeCommand(t, only, "i3-msg", "exit 0")
	t.Setenv("PATH", only)
	if got := powerMethodText(stack, powerOffKind); got != "systemd via systemctl" {
		t.Errorf("powerMethodText without loginctl = %q", got)
	}
	if got := logoutMethodText(stack); got != "i3 via i3-msg" {
		t.Errorf("logoutMethodText with i3-msg = %q", got)
	}

	// With neither, the methods are empty and the dialog leaves the body be.
	t.Setenv("PATH", t.TempDir())
	if got := powerMethodText(stack, powerOffKind); got != "" {
		t.Errorf("powerMethodText with no tools = %q", got)
	}
	if got := logoutMethodText(stack); got != "" {
		t.Errorf("logoutMethodText with no tools = %q", got)
	}
	if got := withMethod("Body.", ""); got != "Body." {
		t.Errorf("withMethod empty = %q", got)
	}
	if got := withMethod("Body.", "x via y"); got != "Body.\n\nUsing x via y." {
		t.Errorf("withMethod = %q", got)
	}
}

func TestLogoutRunsDesktopCommand(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	writeFakeCommand(t, dir, "i3-msg", `printf '%s\n' "$@" > '`+args+`'`)
	t.Setenv("PATH", dir)
	stack := powerStack{Desktop: "i3"}
	if err := logout(stack); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if got := readTrim(t, args); got != "exit" {
		t.Fatalf("i3-msg args = %q, want exit", got)
	}
}

func TestLogoutFallsBackToLoginSession(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	writeFakeCommand(t, dir, "loginctl", `printf '%s\n' "$@" > '`+args+`'`)
	t.Setenv("PATH", dir)
	stack := powerStack{Login: "systemd-logind", Session: "3", Desktop: "i3"}
	if err := logout(stack); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if got := readTrim(t, args); got != "terminate-session 3" {
		t.Fatalf("loginctl args = %q, want terminate-session 3", got)
	}
}

func TestLogoutReportsFailures(t *testing.T) {
	dir := t.TempDir()
	writeFakeCommand(t, dir, "i3-msg", "echo 'no i3' >&2\nexit 1")
	writeFakeCommand(t, dir, "loginctl", "echo 'no logind' >&2\nexit 1")
	t.Setenv("PATH", dir)
	err := logout(powerStack{Login: "systemd-logind", Session: "3", Desktop: "i3"})
	if err == nil {
		t.Fatal("logout succeeded although every candidate failed")
	}
	for _, want := range []string{"no i3", "no logind"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestLogoutNoMethod(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	err := logout(powerStack{Desktop: "i3"})
	if err == nil || !strings.Contains(err.Error(), "no way to log out was found") {
		t.Fatalf("error = %v, want no log out method", err)
	}
	// A login manager that answers but knows no session of ours.
	err = logout(powerStack{Login: "systemd-logind"})
	if err == nil || !strings.Contains(err.Error(), "no login session of yours") {
		t.Fatalf("error = %v, want the missing session", err)
	}
}

func TestLauncherPowerIsDetectedOnce(t *testing.T) {
	l := &launcher{}
	calls := 0
	l.powerDetectFn = func() powerStack {
		calls++
		return powerStack{Init: "openrc", Login: "elogind", Desktop: "i3", Session: "3"}
	}
	if got := l.power(); got.Init != "openrc" {
		t.Fatalf("power() = %+v", got)
	}
	_ = l.power()
	if calls != 1 {
		t.Fatalf("detection ran %d times, want 1", calls)
	}
}

func TestLauncherPowerDispatchesToDetectedStack(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	writeFakeCommand(t, dir, "openrc-shutdown", `printf '%s\n' "$@" > '`+args+`'`)
	t.Setenv("PATH", dir)
	l := &launcher{}
	l.powerDetectFn = func() powerStack {
		return powerStack{Init: "openrc"}
	}
	if err := l.powerOff(); err != nil {
		t.Fatalf("powerOff: %v", err)
	}
	if got := readTrim(t, args); got != "--poweroff now" {
		t.Fatalf("openrc-shutdown args = %q, want --poweroff now", got)
	}
}

func TestLogoutMethodIncludesTheSession(t *testing.T) {
	// The displayed method names the program, not its arguments, so the
	// session id stays out of Preferences; the check is that the login
	// candidate is present only with a session.
	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "exit 0")
	t.Setenv("PATH", dir)
	with := powerStack{Login: "elogind", Session: "9"}
	if got := logoutMethodText(with); got != "elogind via loginctl" {
		t.Errorf("logoutMethodText with session = %q", got)
	}
	without := powerStack{Login: "elogind"}
	if got := logoutMethodText(without); got != "" {
		t.Errorf("logoutMethodText without a session = %q", got)
	}
}
