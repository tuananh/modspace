package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// powerKind is a system action that ends the session or powers the machine.
type powerKind int

const (
	powerOffKind powerKind = iota
	powerRestartKind
	powerSuspendKind
)

// verb is how the messages for k name the action.
func (k powerKind) verb() string {
	switch k {
	case powerOffKind:
		return "shut down"
	case powerRestartKind:
		return "restart"
	default:
		return "suspend"
	}
}

// logindVerb is logind's method for k, and loginctl's subcommand.
func (k powerKind) logindVerb() string {
	switch k {
	case powerOffKind:
		return "poweroff"
	case powerRestartKind:
		return "reboot"
	default:
		return "suspend"
	}
}

// powerStack is what detection found: the init running the machine, the
// login manager answering on the bus, the desktop session and the user's
// session id, when known. Empty Login means no login manager answers.
type powerStack struct {
	Init    string
	Login   string
	Desktop string
	Session string
}

// powerDetect is what detection reads, so tests can fake the machine.
type powerDetect struct {
	initComm func() string
	exists   func(string) bool
	getenv   func(string) string
	// sessions returns the output of `loginctl list-sessions --no-legend`
	// and whether it succeeded. A login manager on the bus makes it
	// succeed, so this is the live check, not a LookPath.
	sessions func() (string, bool)
	uid      func() int
}

func defaultPowerDetect() powerDetect {
	return powerDetect{
		initComm: func() string {
			data, err := os.ReadFile("/proc/1/comm")
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(data))
		},
		exists: func(path string) bool {
			_, err := os.Stat(path)
			return err == nil
		},
		getenv:   os.Getenv,
		sessions: loginctlSessions,
		uid:      os.Getuid,
	}
}

// loginctlSessions asks the login manager for its sessions. loginctl that
// is missing or cannot reach a login manager says that none answers.
func loginctlSessions() (string, bool) {
	path, err := exec.LookPath("loginctl")
	if err != nil {
		return "", false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "list-sessions", "--no-legend").Output()
	if err != nil {
		return "", false
	}
	return string(out), true
}

// detectPower reports the init, login manager and desktop this machine
// runs, and the user's session when a login manager answers.
func detectPower(d powerDetect) powerStack {
	s := powerStack{
		Init:    detectInit(d),
		Desktop: detectDesktop(d.getenv),
	}
	if out, ok := d.sessions(); ok {
		switch {
		case s.Init == "systemd":
			s.Login = "systemd-logind"
		case d.exists("/run/elogind"):
			s.Login = "elogind"
		default:
			s.Login = "login1"
		}
		if id := strings.TrimSpace(d.getenv("XDG_SESSION_ID")); id != "" {
			s.Session = id
		} else if uid := d.uid(); uid >= 0 {
			s.Session = parseLoginSession(out, uid)
		}
	}
	return s
}

// detectInit names the init running as PID 1: from its command name where
// that is specific, then from the runtime markers, so a busybox init that
// starts OpenRC is OpenRC.
func detectInit(d powerDetect) string {
	comm := d.initComm()
	switch comm {
	case "systemd":
		return "systemd"
	case "openrc-init":
		return "openrc"
	case "runit":
		return "runit"
	case "dinit":
		return "dinit"
	}
	if strings.HasPrefix(comm, "s6-") {
		return "s6"
	}
	switch {
	case d.exists("/run/systemd/system"):
		return "systemd"
	case d.exists("/run/openrc"):
		return "openrc"
	case d.exists("/run/runit") || d.exists("/etc/runit"):
		return "runit"
	case d.exists("/run/s6"):
		return "s6"
	case d.exists("/run/dinit"):
		return "dinit"
	}
	if comm == "init" || comm == "busybox" {
		return "sysvinit"
	}
	return "unknown"
}

// detectDesktop names the desktop session from the environment the session
// manager exported, most specific name first: Budgie and the like also say
// GNOME in XDG_CURRENT_DESKTOP.
func detectDesktop(getenv func(string) string) string {
	desktop := strings.ToLower(strings.Join([]string{
		getenv("XDG_CURRENT_DESKTOP"),
		getenv("DESKTOP_SESSION"),
		getenv("XDG_SESSION_DESKTOP"),
	}, " "))
	for _, d := range []struct {
		name    string
		markers []string
	}{
		{"i3", []string{"i3"}},
		{"sway", []string{"sway"}},
		{"hyprland", []string{"hyprland"}},
		{"plasma", []string{"plasma", "kde"}},
		{"budgie", []string{"budgie"}},
		{"cinnamon", []string{"cinnamon"}},
		{"mate", []string{"mate"}},
		{"xfce", []string{"xfce"}},
		{"lxqt", []string{"lxqt"}},
		{"deepin", []string{"deepin", "dde"}},
		{"ukui", []string{"ukui"}},
		{"lxde", []string{"lxde"}},
		{"gnome", []string{"gnome"}},
	} {
		for _, marker := range d.markers {
			if strings.Contains(desktop, marker) {
				return d.name
			}
		}
	}
	return ""
}

// parseLoginSession returns the id of the user's session that has a seat
// from `loginctl list-sessions --no-legend`: the graphical one, where rows
// with the user class are preferred if there are several. A session with no
// seat (a cron or SSH session, the user manager) is skipped.
func parseLoginSession(out string, uid int) string {
	var fallback string
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if id, err := strconv.Atoi(fields[1]); err != nil || id != uid {
			continue
		}
		if seat := fields[3]; seat == "" || seat == "-" {
			continue
		}
		// The columns are SESSION UID USER SEAT LEADER CLASS TTY IDLE SINCE;
		// older loginctl has only the first four.
		if len(fields) >= 6 && fields[5] == "user" {
			return fields[0]
		}
		if fallback == "" {
			fallback = fields[0]
		}
	}
	return fallback
}

// powerInitLabel names the init for people.
func powerInitLabel(init string) string {
	switch init {
	case "systemd":
		return "systemd"
	case "openrc":
		return "OpenRC"
	case "runit":
		return "runit"
	case "sysvinit":
		return "sysvinit"
	case "s6":
		return "s6"
	case "dinit":
		return "dinit"
	case "unknown", "":
		return "unknown init"
	}
	return init
}

// powerDesktopLabel names the desktop for people.
func powerDesktopLabel(desktop string) string {
	switch desktop {
	case "plasma":
		return "KDE Plasma"
	case "gnome":
		return "GNOME"
	case "xfce":
		return "XFCE"
	case "cinnamon":
		return "Cinnamon"
	case "mate":
		return "MATE"
	case "lxqt":
		return "LXQt"
	case "budgie":
		return "Budgie"
	case "hyprland":
		return "Hyprland"
	case "":
		return "unknown desktop"
	}
	return desktop
}

// describe is the detection as one line, for messages and Preferences:
// "systemd · systemd-logind · i3".
func (s powerStack) describe() string {
	login := s.Login
	if login == "" {
		login = "no login manager"
	}
	return strings.Join([]string{powerInitLabel(s.Init), login, powerDesktopLabel(s.Desktop)}, " · ")
}

// powerCommand is one way to do an action: its arguments and the detected
// part of the system that supplies it, for messages.
type powerCommand struct {
	Source string
	Args   []string
}

// powerCandidates returns the commands to try for kind, in order: the login
// manager when one answers, the detected init's own tool, then the tools of
// the init the machine runs. Commands of stacks that were not detected are
// not included; on systemd the generic aliases are skipped because they
// only lead back to systemctl.
func powerCandidates(s powerStack, kind powerKind) []powerCommand {
	var cmds []powerCommand
	seen := map[string]bool{}
	add := func(source string, args ...string) {
		key := strings.Join(args, "\x00")
		if seen[key] {
			return
		}
		seen[key] = true
		cmds = append(cmds, powerCommand{Source: source, Args: args})
	}
	if s.Login != "" {
		add(s.Login, "loginctl", kind.logindVerb())
	}
	switch s.Init {
	case "systemd":
		add("systemd", "systemctl", kind.logindVerb())
	case "openrc":
		switch kind {
		case powerOffKind:
			add("OpenRC", "openrc-shutdown", "--poweroff", "now")
		case powerRestartKind:
			add("OpenRC", "openrc-shutdown", "--reboot", "now")
		}
	case "runit":
		switch kind {
		case powerOffKind:
			add("runit", "shutdown", "-P", "now")
		case powerRestartKind:
			add("runit", "shutdown", "-r", "now")
		case powerSuspendKind:
			add("runit", "zzz")
		}
	}
	if s.Init != "systemd" {
		switch kind {
		case powerOffKind:
			add("init", "shutdown", "-P", "now")
			add("init", "poweroff")
		case powerRestartKind:
			add("init", "shutdown", "-r", "now")
			add("init", "reboot")
		}
	}
	if kind == powerSuspendKind {
		add("pm-utils", "pm-suspend")
	}
	return cmds
}

// logoutCandidates returns the commands to end the desktop session, in
// order: the desktop's own logout where it has one, then the login
// manager's termination of this user's session. It never ends the user's
// other processes: no terminate-user.
func logoutCandidates(s powerStack, sessionID string) []powerCommand {
	var cmds []powerCommand
	add := func(source string, args ...string) {
		cmds = append(cmds, powerCommand{Source: source, Args: args})
	}
	switch s.Desktop {
	case "i3":
		add("i3", "i3-msg", "exit")
	case "sway":
		add("sway", "swaymsg", "exit")
	case "hyprland":
		add("Hyprland", "hyprctl", "dispatch", "exit")
	case "plasma":
		add("KDE Plasma", "qdbus6", "org.kde.Shutdown", "/Shutdown", "org.kde.Shutdown.logout")
		add("KDE Plasma", "qdbus", "org.kde.Shutdown", "/Shutdown", "org.kde.Shutdown.logout")
		add("KDE Plasma", "qdbus6", "org.kde.ksmserver", "/KSMServer", "logout", "0", "0", "0")
		add("KDE Plasma", "qdbus", "org.kde.ksmserver", "/KSMServer", "logout", "0", "0", "0")
	case "gnome", "budgie":
		add("GNOME", "gnome-session-quit", "--logout", "--no-prompt")
	case "xfce":
		add("XFCE", "xfce4-session-logout", "--logout")
	case "cinnamon":
		add("Cinnamon", "cinnamon-session-quit", "--logout", "--no-prompt")
	case "mate":
		add("MATE", "mate-session-save", "--logout")
	case "lxqt":
		add("LXQt", "lxqt-leave", "--logout")
	}
	if s.Login != "" && sessionID != "" {
		add(s.Login, "loginctl", "terminate-session", sessionID)
	}
	return cmds
}

// powerVerifyWait is how long a started action has to fail before modspace
// takes it as under way: shutdown and suspend can keep running while the
// machine goes down or to sleep.
var powerVerifyWait = 2 * time.Second

// runPowerCommand starts args and reports whether it got under way: nil
// when it exited successfully or was still running after powerVerifyWait,
// and its stderr when it exited with a failure in that time.
func runPowerCommand(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("empty command")
	}
	cmd := exec.Command(args[0], args[1:]...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			return nil
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%s: %s", args[0], msg)
		}
		return fmt.Errorf("%s: %v", args[0], err)
	case <-time.After(powerVerifyWait):
		return nil
	}
}

// runPower tries the commands the detected stack offers for kind, in order.
// A command that is not installed is skipped; one that fails in the first
// moments is reported and the next is tried.
func runPower(s powerStack, kind powerKind) error {
	var failures []string
	for _, c := range powerCandidates(s, kind) {
		if _, err := exec.LookPath(c.Args[0]); err != nil {
			continue
		}
		if err := runPowerCommand(c.Args); err == nil {
			return nil
		} else {
			failures = appendUnique(failures, err.Error())
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s (detected: %s)", strings.Join(failures, "; "), s.describe())
	}
	return fmt.Errorf("no way to %s was found (detected: %s)", kind.verb(), s.describe())
}

// logout ends the desktop session through the detected stack.
func logout(s powerStack) error {
	var failures []string
	for _, c := range logoutCandidates(s, s.Session) {
		if _, err := exec.LookPath(c.Args[0]); err != nil {
			continue
		}
		if err := runPowerCommand(c.Args); err == nil {
			return nil
		} else {
			failures = appendUnique(failures, err.Error())
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("%s (detected: %s)", strings.Join(failures, "; "), s.describe())
	}
	if s.Login != "" && s.Session == "" {
		return fmt.Errorf("no login session of yours was found (detected: %s)", s.describe())
	}
	return fmt.Errorf("no way to log out was found (detected: %s)", s.describe())
}

// appendUnique appends msg unless it is already in list.
func appendUnique(list []string, msg string) []string {
	for _, have := range list {
		if have == msg {
			return list
		}
	}
	return append(list, msg)
}

// firstAvailable names the first command of cmds that is installed, as
// "source via program", or "" when there is none.
func firstAvailable(cmds []powerCommand) string {
	for _, c := range cmds {
		if _, err := exec.LookPath(c.Args[0]); err == nil {
			return c.Source + " via " + c.Args[0]
		}
	}
	return ""
}

// powerMethodText names the method kind will use first, for Preferences and
// the confirmation dialog.
func powerMethodText(s powerStack, kind powerKind) string {
	return firstAvailable(powerCandidates(s, kind))
}

// logoutMethodText names the method logout will use first.
func logoutMethodText(s powerStack) string {
	return firstAvailable(logoutCandidates(s, s.Session))
}

// withMethod adds the method an action will use to a confirmation's body,
// so the mechanism is visible before the user commits to it.
func withMethod(body, method string) string {
	if method == "" {
		return body
	}
	return body + "\n\nUsing " + method + "."
}

// power returns what this machine uses for power and session actions,
// detected once per process, and says so in the log.
func (l *launcher) power() powerStack {
	l.powerOnce.Do(func() {
		if l.powerDetectFn != nil {
			l.powerInfo = l.powerDetectFn()
		} else {
			l.powerInfo = detectPower(defaultPowerDetect())
		}
		logf("power: %s", l.powerInfo.describe())
	})
	return l.powerInfo
}

// powerMethod names the method kind will use first.
func (l *launcher) powerMethod(kind powerKind) string {
	return powerMethodText(l.power(), kind)
}

// logoutMethod names the method logout will use first.
func (l *launcher) logoutMethod() string {
	return logoutMethodText(l.power())
}

// powerOff asks the machine to shut down.
func (l *launcher) powerOff() error {
	return runPower(l.power(), powerOffKind)
}

// reboot asks the machine to restart.
func (l *launcher) reboot() error {
	return runPower(l.power(), powerRestartKind)
}

// suspend asks the machine to suspend.
func (l *launcher) suspend() error {
	return runPower(l.power(), powerSuspendKind)
}

// logOut ends the desktop session.
func (l *launcher) logOut() error {
	return logout(l.power())
}
