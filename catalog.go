package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// kind is what a launcher row is. It names the trailing label, the section
// an empty query groups it under, and how activation works.
type kind int

const (
	kindApp kind = iota
	kindCommand
)

// entry is one row of the launcher: an installed application, one of
// modspace's commands, or a query-driven fallback such as opening a pasted URL.
type entry struct {
	id       string
	kind     kind
	name     string
	subtitle string

	// Applications.
	appID string
	path  string

	// Commands and fallbacks.
	glyph *ui.SVG
	tint  tint
	run   func() error

	// Search terms beyond the name.
	keywords []string
	icon     *ui.Bitmap

	// keepOpen commands act inside the palette and do not dismiss it.
	keepOpen bool

	// available, when set, reports whether the entry is offered on this
	// machine; nil offers it always.
	available func() bool
}

func (e entry) isApp() bool { return e.kind == kindApp }

// launcherSection is a titled group of rows. The palette draws these in
// order and flattens them for keyboard selection.
type launcherSection struct {
	id      string
	title   string
	entries []entry
}

// appEntries turns installed applications into rows, sorted by name. Icons
// are attached later, as they decode, so the list can appear without them.
func appEntries(apps []mygo.InstalledApp) []entry {
	out := make([]entry, 0, len(apps))
	seenPath := map[string]bool{}
	for _, app := range apps {
		if app.Path == "" || seenPath[app.Path] {
			continue
		}
		name := strings.TrimSpace(app.Name)
		if name == "" {
			continue
		}
		id := strings.TrimSuffix(app.ID, ".desktop")
		if isModspaceItself(app) {
			continue
		}
		seenPath[app.Path] = true
		keywords := []string{id, strings.ReplaceAll(id, ".", " ")}
		if i := strings.LastIndex(id, "."); i >= 0 {
			keywords = append(keywords, id[i+1:])
		}
		out = append(out, entry{
			id:       "app:" + app.Path,
			kind:     kindApp,
			name:     name,
			subtitle: "Application",
			appID:    app.ID,
			path:     app.Path,
			keywords: keywords,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return lessName(out[i], out[j]) })
	return out
}

// isModspaceItself keeps packaged copies of modspace out of its own results.
func isModspaceItself(app mygo.InstalledApp) bool {
	id := strings.ToLower(app.ID)
	name := strings.ToLower(strings.TrimSpace(app.Name))
	path := strings.ToLower(app.Path)
	if strings.Contains(id, "dev.modspace.launcher") || strings.Contains(id, "modspace.desktop") ||
		(name == "modspace" && strings.Contains(path, "modspace")) {
		return true
	}
	// Hide a leftover package from before the rename.
	return strings.Contains(id, "dev.cue.launcher") || strings.Contains(id, "cue.desktop") ||
		(name == "cue" && strings.Contains(path, "cue"))
}

// loadIcons fills in the application icons, keeping the rows that already
// have one. It runs off the main thread; Shell.FileIcon hops to the main
// thread for each icon.
func (l *launcher) loadIcons(entries []entry) []entry {
	px := l.iconPixels()
	out := append([]entry(nil), entries...)
	for i := range out {
		if out[i].kind != kindApp {
			continue
		}
		if l.iconCache[out[i].path] != nil {
			out[i].icon = l.iconCache[out[i].path]
			continue
		}
		data, err := mygo.Shell.FileIcon(out[i].path, px)
		if err != nil {
			continue
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			continue
		}
		l.iconCache[out[i].path] = bitmap
		out[i].icon = bitmap
		saveCachedIcon(out[i].path, px, l.iconTheme, data)
	}
	return out
}

func extensionCommandIcon(dir, manifestIcon string, commandIcon any) *ui.Bitmap {
	icon := extensionIconString(commandIcon)
	if icon == "" {
		icon = manifestIcon
	}
	if icon == "" {
		icon = "icon.png"
	}
	for _, base := range []string{filepath.Join(dir, "assets"), dir} {
		path := icon
		if !filepath.IsAbs(path) {
			path = filepath.Join(base, filepath.FromSlash(icon))
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		bmp, err := ui.DecodeBitmapScaled(data, 64)
		if err == nil {
			return bmp
		}
	}
	return nil
}

func extensionIconString(value any) string {
	switch icon := value.(type) {
	case string:
		return icon
	case map[string]any:
		for _, key := range []string{"source", "light", "dark"} {
			if s, ok := icon[key].(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// commandEntries is modspace's own command set: system actions, settings and the
// launcher itself.
func (l *launcher) commandEntries() []entry {
	home, _ := os.UserHomeDir()
	entries := []entry{
		{
			id: "cmd:clipboard", kind: kindCommand, name: "Clipboard History", subtitle: "Command",
			glyph: glyphClipboard, tint: tintIndigo,
			keywords: []string{"clipboard", "paste", "history", "recent", "copy"},
			keepOpen: true,
			run: func() error {
				l.openClipboard()
				return nil
			},
		},
		{
			id: "cmd:emoji", kind: kindCommand, name: "Emoji Search", subtitle: "Command",
			glyph: glyphSmile, tint: tintOrange,
			keywords: []string{"emoji", "emoticon", "smiley", "reaction", "icon", "picker"},
			keepOpen: true,
			run: func() error {
				l.openEmoji()
				return nil
			},
		},
		{
			id: "cmd:weather", kind: kindCommand, name: "Weather", subtitle: "Command",
			glyph: glyphSun, tint: tintOrange,
			keywords: []string{"weather", "forecast", "temperature", "rain", "climate", "humidity", "wind"},
			keepOpen: true,
			run: func() error {
				l.openWeather()
				return nil
			},
		},
		{
			id: "cmd:ai", kind: kindCommand, name: "Quick AI", subtitle: "Command",
			glyph: glyphSpark, tint: tintPurple,
			keywords: []string{"ai", "ask", "chat", "gpt", "llm", "assistant", "question"},
			keepOpen: true,
			run: func() error {
				l.openAI()
				return nil
			},
		},
		{
			id: "cmd:terminal", kind: kindCommand, name: "Open Terminal", subtitle: "Command",
			glyph: glyphTerminal, tint: tintGreen,
			keywords: []string{"shell", "console", "kitty", "alacritty", "foot", "gnome terminal", "konsole"},
			run:      l.openTerminal,
		},
		{
			id: "cmd:files", kind: kindCommand, name: "Open Files", subtitle: "Command",
			glyph: glyphFolder, tint: tintBlue,
			keywords: []string{"home", "folder", "nautilus", "thunar", "dolphin", "file manager"},
			run: func() error {
				if home == "" {
					return os.ErrNotExist
				}
				return mygo.Shell.OpenPath(home)
			},
		},
		{
			id: "cmd:settings", kind: kindCommand, name: "System Settings", subtitle: "Command",
			glyph: glyphGear, tint: tintGray,
			keywords:  []string{"control center", "gnome control center", "preferences", "settings"},
			available: l.systemSettingsAvailable,
			run:       l.openSystemSettings,
		},
		{
			id: "cmd:lock", kind: kindCommand, name: "Lock Screen", subtitle: "Command",
			glyph: glyphLock, tint: tintOrange,
			keywords: []string{"lock", "screensaver", "loginctl", "i3lock", "swaylock"},
			run:      l.lockScreen,
		},
		{
			id: "cmd:logout", kind: kindCommand, name: "Log Out", subtitle: "Command",
			glyph: glyphLogout, tint: tintOrange,
			keywords: []string{"logout", "log out", "sign out", "exit session", "leave"},
			keepOpen: true,
			run: func() error {
				l.pending.Set(&confirmRequest{
					title:       "Log out of this session?",
					body:        withMethod("All applications will close, and you will return to the login screen.", l.logoutMethod()),
					action:      "Log Out",
					glyph:       glyphLogout,
					tint:        tintOrange,
					destructive: true,
					run:         l.systemLogout,
				})
				return nil
			},
		},
		{
			id: "cmd:restart", kind: kindCommand, name: "Restart", subtitle: "Command",
			glyph: glyphRefresh, tint: tintOrange,
			keywords: []string{"restart", "reboot", "reset", "power cycle"},
			keepOpen: true,
			run: func() error {
				l.pending.Set(&confirmRequest{
					title:       "Restart this computer?",
					body:        withMethod("All running applications will close. Unsaved work may be lost.", l.powerMethod(powerRestartKind)),
					action:      "Restart",
					glyph:       glyphRefresh,
					tint:        tintOrange,
					destructive: true,
					run:         l.systemReboot,
				})
				return nil
			},
		},
		{
			id: "cmd:shutdown", kind: kindCommand, name: "Shut Down", subtitle: "Command",
			glyph: glyphPower, tint: tintRed,
			keywords: []string{"shutdown", "shut down", "power off", "poweroff", "halt", "turn off"},
			keepOpen: true,
			run: func() error {
				l.pending.Set(&confirmRequest{
					title:       "Shut down this computer?",
					body:        withMethod("All running applications will close. Unsaved work may be lost.", l.powerMethod(powerOffKind)),
					action:      "Shut Down",
					glyph:       glyphPower,
					tint:        tintRed,
					destructive: true,
					run:         l.systemPoweroff,
				})
				return nil
			},
		},
		{
			id: "cmd:suspend", kind: kindCommand, name: "Suspend", subtitle: "Command",
			glyph: glyphMoon, tint: tintIndigo,
			keywords: []string{"sleep", "suspend", "systemctl"},
			run:      l.suspend,
		},
		{
			id: "cmd:screenshot", kind: kindCommand, name: "Take Screenshot", subtitle: "Command",
			glyph: glyphCamera, tint: tintPurple,
			keywords: []string{"screenshot", "screen capture", "grim", "import", "snip"},
			run:      l.takeScreenshot,
		},
		{
			id: "cmd:volume-mute", kind: kindCommand, name: "Toggle Mute", subtitle: "Command",
			glyph: glyphVolumeMute, tint: tintRed,
			keywords: []string{"mute", "unmute", "silence", "sound", "audio", "volume"},
			keepOpen: true,
			run:      l.volumeToggleMute,
		},
		{
			id: "cmd:volume-set", kind: kindCommand, name: "Set Volume…", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio"},
			keepOpen: true,
			run: func() error {
				l.openVolumePrompt()
				return nil
			},
		},
		{
			id: "cmd:volume-0", kind: kindCommand, name: "Set Volume to 0%", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio", "0", "0%"},
			keepOpen: true,
			run:      func() error { return l.volumePreset(0) },
		},
		{
			id: "cmd:volume-25", kind: kindCommand, name: "Set Volume to 25%", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio", "25", "25%"},
			keepOpen: true,
			run:      func() error { return l.volumePreset(25) },
		},
		{
			id: "cmd:volume-50", kind: kindCommand, name: "Set Volume to 50%", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio", "50", "50%"},
			keepOpen: true,
			run:      func() error { return l.volumePreset(50) },
		},
		{
			id: "cmd:volume-75", kind: kindCommand, name: "Set Volume to 75%", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio", "75", "75%"},
			keepOpen: true,
			run:      func() error { return l.volumePreset(75) },
		},
		{
			id: "cmd:volume-100", kind: kindCommand, name: "Set Volume to 100%", subtitle: "Command",
			glyph: glyphVolume, tint: tintSky,
			keywords: []string{"volume", "set", "level", "percent", "sound", "audio", "100", "100%"},
			keepOpen: true,
			run:      func() error { return l.volumePreset(100) },
		},
		{
			id: "cmd:preferences", kind: kindCommand, name: "modspace Preferences", subtitle: "Command",
			glyph: glyphSliders, tint: tintSlate,
			keywords: []string{"settings", "preferences", "shortcut", "hotkey", "login", "options"},
			keepOpen: true,
			run: func() error {
				l.openSettings()
				return nil
			},
		},
		{
			id: "cmd:reload", kind: kindCommand, name: "Reload Applications", subtitle: "Command",
			glyph: glyphRefresh, tint: tintTeal,
			keywords: []string{"refresh", "rescan", "reload", "apps"},
			keepOpen: true,
			run: func() error {
				l.reloadApps(true)
				return nil
			},
		},
		{
			id: "cmd:about", kind: kindCommand, name: "About modspace", subtitle: "Command",
			glyph: glyphInfo, tint: tintSky,
			keywords: []string{"about", "version", "info", "modspace"},
			keepOpen: true,
			run: func() error {
				l.about.Set(true)
				return nil
			},
		},
		{
			id: "cmd:quit", kind: kindCommand, name: "Quit modspace", subtitle: "Command",
			glyph: glyphPower, tint: tintRed,
			keywords: []string{"quit", "exit", "close"},
			run: func() error {
				mygo.App.Quit()
				return nil
			},
		},
	}
	for _, command := range l.cfg.AICommands {
		command := command
		if strings.TrimSpace(command.Name) == "" || strings.TrimSpace(command.Prompt) == "" {
			continue
		}
		keywords := []string{"ai", "command", command.Name, command.Keyword}
		entries = append(entries, entry{
			id:       "cmd:ai-command:" + command.ID,
			kind:     kindCommand,
			name:     command.Name,
			subtitle: "AI Command",
			glyph:    glyphSpark,
			tint:     tintPurple,
			keywords: keywords,
			keepOpen: true,
			run: func() error {
				l.runAICommand(command)
				return nil
			},
		})
	}
	if l.cfg.ExtensionsEnabled {
		for _, ext := range l.cfg.Extensions {
			manifest, err := readExtensionManifest(ext.Dir)
			if err != nil {
				continue
			}
			for _, command := range manifest.Commands {
				if command.DisabledByDefault || command.Mode != "view" || command.Name == "" {
					continue
				}
				ext, command := ext, command
				title := command.Title
				if title == "" {
					title = command.Name
				}
				entries = append(entries, entry{
					id:       "extension:" + ext.Slug + "/" + command.Name,
					kind:     kindCommand,
					name:     title,
					subtitle: manifest.Title,
					glyph:    glyphGlobe,
					icon:     extensionCommandIcon(ext.Dir, manifest.Icon, command.Icon),
					tint:     tintRed,
					keywords: []string{ext.Name, ext.Slug, command.Name, "extension", "raycast"},
					keepOpen: true,
					run: func() error {
						l.openExtensionCommand(ext.Dir, command.Name, manifest.Title, title)
						return nil
					},
				})
			}
		}
	}
	return entries
}

// availableEntries drops the entries this machine does not offer.
func availableEntries(all []entry) []entry {
	offered := make([]entry, 0, len(all))
	for _, e := range all {
		if e.available == nil || e.available() {
			offered = append(offered, e)
		}
	}
	return offered
}

// buildSections lays out what the palette shows for a query: Favorites and
// Suggestions for the empty field, per-kind sections below them, one
// Results section while searching, and the query's own fallbacks.
func buildSections(all []entry, query string, favoritesKeys []string, cfg *config, now time.Time, askAI func(string), runTerminal func(string) error) []launcherSection {
	q := strings.TrimSpace(query)
	if command, ok := terminalCommandFromQuery(q); ok {
		if command == "" {
			return nil
		}
		return []launcherSection{{
			id:      "terminal",
			entries: []entry{terminalCommandEntry(command, runTerminal)},
		}}
	}
	if q != "" {
		results := rank(all, q, cfg, now)
		if len(results) > 60 {
			results = results[:60]
		}
		var sections []launcherSection
		if len(results) > 0 {
			sections = append(sections, launcherSection{id: "results", title: "Results", entries: results})
		}
		if fallbacks := fallbackEntries(q, askAI); len(fallbacks) > 0 {
			sections = append(sections, launcherSection{id: "fallbacks", entries: fallbacks})
		}
		return sections
	}

	var favorites, suggestions, apps, commands []entry
	byID := make(map[string]entry, len(all))
	for _, e := range all {
		byID[e.id] = e
		switch e.kind {
		case kindApp:
			apps = append(apps, e)
		case kindCommand:
			commands = append(commands, e)
		}
	}
	for _, id := range favoritesKeys {
		if e, ok := byID[id]; ok {
			favorites = append(favorites, e)
		}
	}
	sort.SliceStable(apps, func(i, j int) bool { return lessName(apps[i], apps[j]) })
	sort.SliceStable(commands, func(i, j int) bool { return lessName(commands[i], commands[j]) })

	// Suggestions mix ordinary applications the user is likely to want with
	// two commands, so a first run still offers something to do beyond the
	// alphabetical app list. Used apps come first, then the well-known ones,
	// and only then the rest.
	used := func(e entry) bool {
		if slices.Contains(favoritesKeys, e.id) {
			return true
		}
		return slices.ContainsFunc(suggestions, func(s entry) bool { return s.id == e.id })
	}
	for _, e := range byFrecency(apps, cfg, now) {
		if len(suggestions) >= 2 {
			break
		}
		if used(e) || cfg.frecency(e.id, now) == 0 {
			continue
		}
		suggestions = append(suggestions, e)
	}
	for _, want := range []string{"kitty", "alacritty", "ghostty", "terminal", "konsole", "wezterm", "foot", "pcman file manager", "nautilus", "thunar", "dolphin", "files", "discord", "slack", "spotify", "steam", "code", "gimp", "libreoffice", "mpv", "vlc"} {
		if len(suggestions) >= 3 {
			break
		}
		for _, e := range apps {
			if used(e) {
				continue
			}
			lower := strings.ToLower(e.name)
			if strings.Contains(lower, want) {
				suggestions = append(suggestions, e)
				break
			}
		}
	}
	for _, e := range apps {
		if len(suggestions) >= 3 {
			break
		}
		if !used(e) {
			suggestions = append(suggestions, e)
		}
	}
	commandPicks := 0
	for _, id := range []string{"cmd:terminal", "cmd:settings", "cmd:lock", "cmd:screenshot", "cmd:files"} {
		if commandPicks >= 2 {
			break
		}
		for _, e := range commands {
			if e.id == id && !used(e) {
				suggestions = append(suggestions, e)
				commandPicks++
				break
			}
		}
	}

	// A row appears in one section only: Favorites and Suggestions are
	// shortcuts, and the long lists below hold what they leave.
	shown := map[string]bool{}
	for _, e := range favorites {
		shown[e.id] = true
	}
	for _, e := range suggestions {
		shown[e.id] = true
	}
	restApps := make([]entry, 0, len(apps))
	for _, e := range apps {
		if !shown[e.id] {
			restApps = append(restApps, e)
		}
		shown[e.id] = true
	}
	restCommands := make([]entry, 0, len(commands))
	for _, e := range commands {
		if !shown[e.id] {
			restCommands = append(restCommands, e)
		}
	}

	var sections []launcherSection
	if len(favorites) > 0 {
		sections = append(sections, launcherSection{id: "favorites", title: "Favorites", entries: favorites})
	}
	if len(suggestions) > 0 {
		sections = append(sections, launcherSection{id: "suggestions", title: "Suggestions", entries: suggestions})
	}
	if len(restApps) > 0 {
		sections = append(sections, launcherSection{id: "applications", title: "Applications", entries: restApps})
	}
	if len(restCommands) > 0 {
		sections = append(sections, launcherSection{id: "commands", title: "Commands", entries: restCommands})
	}
	return sections
}

// listRow is one visual row of the palette: a section header, or an entry.
// The whole palette is one keyed For over these, so rows that stop matching
// a query disappear cleanly instead of lingering as stale elements.
type listRow struct {
	key    string
	header bool
	title  string
	entry  entry
}

func buildRows(sections []launcherSection) []listRow {
	var rows []listRow
	for _, sec := range sections {
		if sec.title != "" {
			rows = append(rows, listRow{key: "h:" + sec.id, header: true, title: sec.title})
		}
		for _, e := range sec.entries {
			rows = append(rows, listRow{key: e.id, entry: e})
		}
	}
	return rows
}

func rowsEqual(a, b []listRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].key != b[i].key || a[i].header != b[i].header || a[i].title != b[i].title {
			return false
		}
		if !a[i].header {
			ea, eb := a[i].entry, b[i].entry
			if ea.name != eb.name || ea.subtitle != eb.subtitle || ea.path != eb.path {
				return false
			}
		}
	}
	return true
}

// fallbackEntries are the rows a query itself supplies: an address to open,
// or the search engine. They exist only while the query does.
func fallbackEntries(query string, askAI func(string)) []entry {
	var out []entry
	if u, ok := detectURL(query); ok {
		out = append(out, entry{
			id:       "url:" + u,
			kind:     kindCommand,
			name:     "Open " + u,
			subtitle: "Link",
			glyph:    glyphGlobe,
			tint:     tintSky,
			keywords: []string{"open", "url", "browser", "link"},
			run:      func() error { return mygo.Shell.OpenExternal(u) },
		})
	}
	q := strings.TrimSpace(query)
	if q != "" && askAI != nil {
		out = append(out, entry{
			id:       "ai:" + q,
			kind:     kindCommand,
			name:     "Quick AI",
			subtitle: "Command",
			glyph:    glyphSpark,
			tint:     tintPurple,
			keywords: []string{"ai", "ask", "chat", "gpt", "llm", "assistant"},
			keepOpen: true,
			run: func() error {
				askAI(q)
				return nil
			},
		})
	}
	if q != "" {
		out = append(out, entry{
			id:       "web:" + q,
			kind:     kindCommand,
			name:     "Search the Web for “" + q + "”",
			subtitle: "Search",
			glyph:    glyphGlobe,
			tint:     tintBlue,
			keywords: []string{"search", "web", "browser", "google", "duckduckgo"},
			run:      func() error { return mygo.Shell.OpenExternal(webSearchURL(q)) },
		})
	}
	return out
}

// terminalCommandEntry is the single row a ">command" query shows. It runs
// the command in the default terminal.
func terminalCommandEntry(command string, run func(string) error) entry {
	return entry{
		id:       "terminal-command:" + command,
		kind:     kindCommand,
		name:     "Run command in Terminal",
		subtitle: command,
		glyph:    glyphTerminal,
		tint:     tintGreen,
		keywords: []string{"terminal", "run", "command", "shell"},
		run: func() error {
			if run == nil {
				return errors.New("no terminal command runner")
			}
			return run(command)
		},
	}
}

// flatten returns the selectable rows of sections in visual order.
func flatten(sections []launcherSection) []entry {
	var out []entry
	for _, sec := range sections {
		out = append(out, sec.entries...)
	}
	return out
}

// sectionsEqual compares what the view draws, not the closures inside.
func sectionsEqual(a, b []launcherSection) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].id != b[i].id || a[i].title != b[i].title || len(a[i].entries) != len(b[i].entries) {
			return false
		}
		for j := range a[i].entries {
			ea, eb := a[i].entries[j], b[i].entries[j]
			if ea.id != eb.id || ea.name != eb.name || ea.subtitle != eb.subtitle || ea.path != eb.path {
				return false
			}
		}
	}
	return true
}

// logf is log.Printf with modspace's prefix.
func logf(format string, args ...any) {
	log.Printf("modspace: "+format, args...)
}
