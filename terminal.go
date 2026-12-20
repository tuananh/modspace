package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// terminalCandidates returns the commands to try to open a terminal: the
// program $TERMINAL names, first, since that is the user's choice, then the
// terminals modspace knows.
func terminalCandidates(getenv func(string) string) [][]string {
	var cmds [][]string
	if fields := strings.Fields(getenv("TERMINAL")); len(fields) > 0 {
		cmds = append(cmds, fields)
	}
	for _, name := range []string{
		"x-terminal-emulator", "ghostty", "foot", "alacritty", "kitty",
		"wezterm", "gnome-terminal", "konsole", "xfce4-terminal",
		"qterminal", "lxterminal", "terminator", "tilix", "urxvt", "st",
		"xterm", "guake", "yakuake",
	} {
		cmds = append(cmds, []string{name})
	}
	return cmds
}

// startTerminal starts the first candidate that exists. The terminal is
// released so modspace is not its parent process.
func startTerminal(candidates [][]string) error {
	for _, args := range candidates {
		if len(args) == 0 {
			continue
		}
		path, err := exec.LookPath(args[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, args[1:]...)
		if err := cmd.Start(); err != nil {
			continue
		}
		_ = cmd.Process.Release()
		return nil
	}
	return errors.New("no terminal emulator was found")
}

// openTerminal starts the user's terminal emulator: $TERMINAL when it names
// one that can start, then the terminals modspace knows.
func (l *launcher) openTerminal() error {
	return startTerminal(terminalCandidates(os.Getenv))
}

// openTerminalCommand opens the same default terminal, running command in
// it. The terminal stays open with the user's shell after command exits.
func (l *launcher) openTerminalCommand(command string) error {
	if strings.TrimSpace(command) == "" {
		return errors.New("no command to run")
	}
	return startTerminal(terminalCommandCandidates(os.Getenv, command))
}

// terminalCommandFromQuery reads the leading ">" of a query. It reports the
// command after it, and whether the query is in terminal-command mode. A
// bare ">" reports an empty command.
func terminalCommandFromQuery(query string) (string, bool) {
	q := strings.TrimSpace(query)
	if !strings.HasPrefix(q, ">") {
		return "", false
	}
	return strings.TrimSpace(strings.TrimPrefix(q, ">")), true
}

// terminalCommandCandidates returns the commands to try to open a terminal
// that runs command, in the same preference order as terminalCandidates.
func terminalCommandCandidates(getenv func(string) string, command string) [][]string {
	run := terminalRunArgs(getenv, command)
	var cmds [][]string
	for _, args := range terminalCandidates(getenv) {
		if withCommand := terminalCommandArgs(args, run); withCommand != nil {
			cmds = append(cmds, withCommand)
		}
	}
	return cmds
}

// terminalCommandArgs adapts a terminal's own argv (from $TERMINAL or the
// known list) so it runs commandArgs. Terminals disagree on the flag: most
// take -e, gnome-terminal takes --, xfce4-terminal and terminator take -x,
// wezterm needs start, kitty and foot take the command positionally, and
// guake takes a single command string. nil means the terminal cannot take a
// command.
func terminalCommandArgs(args, commandArgs []string) []string {
	out := append([]string(nil), args...)
	switch filepath.Base(args[0]) {
	case "kitty", "foot", "footclient":
		return append(out, commandArgs...)
	case "wezterm":
		if !slices.Contains(out[1:], "start") {
			out = append(out, "start")
		}
		return append(append(out, "--"), commandArgs...)
	case "gnome-terminal":
		return append(append(out, "--"), commandArgs...)
	case "xfce4-terminal", "terminator":
		return append(append(out, "-x"), commandArgs...)
	case "guake":
		return append(out, "-e", shellJoin(commandArgs))
	case "yakuake":
		// Yakuake has no command-line option for running a command.
		return nil
	default:
		return append(append(out, "-e"), commandArgs...)
	}
}

// terminalRunArgs returns the argv the terminal should run. The user's
// shell executes command, then replaces itself with an interactive shell so
// the window stays open and the output remains readable. An outer POSIX
// shell keeps the continuation running even if command has a syntax error.
func terminalRunArgs(getenv func(string) string, command string) []string {
	shell := strings.TrimSpace(getenv("SHELL"))
	if shell == "" {
		shell = "/bin/sh"
	}
	script := shellQuote(shell) + " -i -c " + shellQuote(command) + "; exec " + shellQuote(shell)
	return []string{"/bin/sh", "-c", script}
}

// shellQuote returns s quoted as one word for a POSIX shell.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

// shellJoin renders an argv as a shell command line.
func shellJoin(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = shellQuote(arg)
	}
	return strings.Join(quoted, " ")
}
