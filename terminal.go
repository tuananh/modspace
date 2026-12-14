package main

import "strings"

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
