package main

import "strings"

// launchView maps the small CLI vocabulary to a palette view. Add future
// entry points here, not as special cases in the window code.
type launchView struct {
	name string
	open func(*launcher)
}

var launchViews = []launchView{
	{"emoji", func(l *launcher) { l.openEmoji() }},
	{"ai", func(l *launcher) { l.openAI() }},
	{"clipboard", func(l *launcher) { l.openClipboard() }},
	{"settings", func(l *launcher) { l.openSettings() }},
}

func normalizeLaunchView(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	switch name {
	case "emoji", "emojis", "emoticon":
		return "emoji"
	case "ai", "ask", "chat":
		return "ai"
	case "clipboard", "clips":
		return "clipboard"
	case "settings", "preferences", "prefs":
		return "settings"
	}
	return ""
}

// parseLaunchView reads "modspace --view emoji" or
// "modspace --view=emoji". Bare positional words stay unclaimed for future
// CLI features.
func parseLaunchView(args []string) string {
	for i, arg := range args {
		if arg == "--view" && i+1 < len(args) {
			return normalizeLaunchView(args[i+1])
		}
		if strings.HasPrefix(arg, "--view=") {
			return normalizeLaunchView(strings.TrimPrefix(arg, "--view="))
		}
	}
	return ""
}

// showView shows the palette and opens a requested view. An empty view is
// the normal application search.
func (l *launcher) showView(name string) {
	l.show()
	if l.panel == nil {
		return
	}
	for _, view := range launchViews {
		if view.name == name {
			view.open(l)
			return
		}
	}
}

// parseLaunchToggle reports whether the process should toggle the running
// palette. Compositor shortcuts use "modspace --toggle" as the fallback when
// no global shortcut can be registered.
func parseLaunchToggle(args []string) bool {
	for _, arg := range args {
		if arg == "--toggle" || arg == "-t" {
			return true
		}
	}
	return false
}
