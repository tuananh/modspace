package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func testLauncher(t *testing.T) (*launcher, *config, *ui.Tester) {
	return testLauncherWithDesktop(t, "i3")
}

func testLauncherWithDesktop(t *testing.T, desktop string) (*launcher, *config, *ui.Tester) {
	t.Helper()
	cfg := defaultConfig()
	cfg.path = filepath.Join(t.TempDir(), "config.json")
	cfg.Favorites = []string{"app:/apps/firefox.desktop"}
	d := mygo.Display{WorkArea: mygo.Rectangle{Width: 3840, Height: 2160}, ScaleFactor: 1}
	m := newPaletteMetrics(newMetrics(d, 0))
	l := newLauncher(cfg, m, newLook(m), d)
	l.winW, l.winH = m.panelW, m.panelH
	var launched []string
	l.launchApp = func(app mygo.InstalledApp) error {
		launched = append(launched, app.Name)
		return nil
	}
	l.openExternal = func(string) error { return nil }
	l.openPath = func(string) error { return nil }
	l.notify = func(string, string) {}
	l.after = func(time.Duration, func()) {}
	l.onHide = func() { launched = append(launched, "--hidden") }
	l.systemPoweroff = func() error { return nil }
	l.systemReboot = func() error { return nil }
	l.systemLogout = func() error { return nil }
	l.powerDetectFn = func() powerStack {
		return powerStack{Init: "systemd", Login: "systemd-logind", Desktop: desktop, Session: "1"}
	}
	l.setSystemTheme = func(bool) {}
	l.volumeSet = func(int) error { return nil }
	l.volumeToggle = func() error { return nil }
	l.volumeStatus = func() (int, bool, error) { return 50, false, nil }
	loginOn := false
	l.openAtLogin = func() bool { return loginOn }
	l.setOpenAtLogin = func(v bool) error { loginOn = v; return nil }
	apps := []mygo.InstalledApp{
		{Name: "Code - OSS", ID: "code-oss.desktop", Path: "/apps/code-oss.desktop"},
		{Name: "Firefox", ID: "firefox.desktop", Path: "/apps/firefox.desktop"},
		{Name: "Peek", ID: "peek.desktop", Path: "/apps/peek.desktop"},
	}
	entries := appEntries(apps)
	entries = append(entries, l.commands...)
	l.entries.Set(entries)
	l.favorites.Set([]string{"app:/apps/firefox.desktop"})
	l.loading.Set(false)
	tt := ui.NewTester(l.view, l.winW, l.winH)
	tt.Frame()
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("signals read outside a binding: %v", u)
		}
	})
	_ = launched
	return l, cfg, tt
}

func TestViewSearchAndOpen(t *testing.T) {
	l, _, tt := testLauncher(t)
	var launched []string
	l.launchApp = func(app mygo.InstalledApp) error {
		launched = append(launched, app.Name)
		return nil
	}
	if !tt.HasText("Favorites") || !tt.HasText("Firefox") {
		t.Fatalf("empty state texts: %v", tt.Texts())
	}
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("code")
	tt.Frame()
	if !tt.HasText("Code - OSS") {
		t.Fatalf("no result: %v", tt.Texts())
	}
	if tt.HasText("Peek") {
		t.Fatalf("Peek leaked into results: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(launched) != 1 || launched[0] != "Code - OSS" {
		t.Fatalf("launched %v", launched)
	}
	if l.cfg.frecency("app:/apps/code-oss.desktop", l.now()) == 0 {
		t.Error("opening did not record usage")
	}
}

func TestViewEscapeClearsThenHides(t *testing.T) {
	l, _, tt := testLauncher(t)
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("fire")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if got := l.query.Peek(); got != "" {
		t.Fatalf("Escape left %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
}

func TestViewArrowChoice(t *testing.T) {
	l, _, tt := testLauncher(t)
	if l.chosen.Peek() == "" {
		t.Fatal("nothing chosen")
	}
	first := l.chosen.Peek()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if l.chosen.Peek() == first {
		t.Errorf("Down did not move from %q", first)
	}
	tt.Key(0, ui.KeyUp)
	tt.Frame()
	if l.chosen.Peek() != first {
		t.Errorf("Up did not return to %q (got %q)", first, l.chosen.Peek())
	}
}

func TestViewFavoriteToggle(t *testing.T) {
	l, cfg, tt := testLauncher(t)
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	l.toggleFavorite()
	tt.Frame()
	// The first row is Firefox, already a favorite: the toggle removes it.
	if cfg.isFavorite("app:/apps/firefox.desktop") {
		t.Fatal("favorite was not removed")
	}
	if len(l.favorites.Peek()) != 0 {
		t.Fatalf("favorites signal was not updated: %v", l.favorites.Peek())
	}
}

func settingsTester(t *testing.T, l *launcher) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(l.settingsWindow, 900, 600)
	tt.Frame()
	t.Cleanup(func() {
		if u := tt.Untracked(); len(u) > 0 {
			t.Errorf("signals read outside a binding: %v", u)
		}
	})
	return tt
}

func TestViewSettingsWindow(t *testing.T) {
	l, _, _ := testLauncher(t)
	tt := settingsTester(t, l)
	if !tt.HasText("Show modspace") || !tt.HasText("Open at Login") {
		t.Fatalf("no General settings: %v", tt.Texts())
	}
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Interface Scale") || !tt.HasText("Rounded Corners") || !tt.HasText("Theme") {
		t.Fatalf("no Appearance settings: %v", tt.Texts())
	}
	if err := tt.Click("Data"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Open Config File") || !tt.HasText("Reset Usage") {
		t.Fatalf("no Data settings: %v", tt.Texts())
	}
	if err := tt.Click("Applications"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Installed apps") || !tt.HasText("Reload") {
		t.Fatalf("no Applications settings: %v", tt.Texts())
	}
	if err := tt.Click("AI"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("API key") || !tt.HasText("Endpoint") || !tt.HasText("Default model") || !tt.HasText("Load Models") {
		t.Fatalf("no AI settings: %v", tt.Texts())
	}
}

func TestViewActionsMenu(t *testing.T) {
	l, _, tt := testLauncher(t)
	tt.Key(ui.Ctrl, ui.KeyK)
	tt.Frame()
	if !tt.HasText("Copy Name") || !tt.HasText("Show in File Manager") {
		t.Fatalf("menu: %v", tt.Texts())
	}
	if l.menu.Peek() != menuActions {
		t.Fatal("menu is not open")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if l.menu.Peek() != menuNone {
		t.Fatal("Escape did not close the menu")
	}
}

func TestQuickWebAppearsWithQuery(t *testing.T) {
	_, _, tt := testLauncher(t)
	if tt.HasText("Quick Web") {
		t.Fatal("Quick Web shown for the empty query")
	}
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("term")
	tt.Frame()
	if !strings.Contains(strings.Join(tt.Texts(), "\n"), "Quick Web") {
		t.Fatalf("no Quick Web: %v", tt.Texts())
	}
}

func TestViewTerminalCommand(t *testing.T) {
	_, _, tt := testLauncher(t)
	dir := t.TempDir()
	marker := filepath.Join(dir, "args")
	term := filepath.Join(dir, "custom-term")
	writeFakeTerminal(t, term, marker)
	t.Setenv("TERMINAL", term)
	t.Setenv("SHELL", "/bin/sh")
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type(">")
	tt.Frame()
	if !tt.HasText("Type a command after > to run it in your terminal.") {
		t.Fatalf("bare > showed no hint: %v", tt.Texts())
	}
	tt.Type("top")
	tt.Frame()
	if !tt.HasText("Run command in Terminal") || !tt.HasText("top") {
		t.Fatalf("no terminal command row: %v", tt.Texts())
	}
	texts := strings.Join(tt.Texts(), "\n")
	if tt.HasText("Quick Web") || tt.HasText("Quick AI") || strings.Contains(texts, "Search the Web") {
		t.Fatalf("other fallbacks shown for terminal command: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	waitForFile(t, marker)
	got, err := os.ReadFile(marker)
	if err != nil {
		t.Fatalf("read marker: %v", err)
	}
	if !strings.Contains(string(got), "top") {
		t.Fatalf("terminal args %q did not include the command", got)
	}
}

func TestViewSystemConfirmation(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.after = func(_ time.Duration, fn func()) { fn() }
	ran := ""
	l.systemReboot = func() error { ran = "reboot"; return nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reboot")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if l.pending.Peek() == nil {
		t.Fatal("restart did not ask for confirmation")
	}
	if !tt.HasText("Restart this computer?") {
		t.Fatalf("no confirmation card: %v", tt.Texts())
	}
	if ran != "" {
		t.Fatal("restart ran before confirmation")
	}
	if l.cfg.frecency("cmd:restart", l.now()) != 0 {
		t.Fatal("an unconfirmed command was counted as used")
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if l.confirmChoice.Peek() != 1 {
		t.Fatalf("confirm choice = %d, want action", l.confirmChoice.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if ran != "reboot" {
		t.Fatalf("confirm ran %q", ran)
	}
	if l.pending.Peek() != nil {
		t.Fatal("confirmation stayed open")
	}
}

func TestViewSystemConfirmationDefaultsCancel(t *testing.T) {
	l, _, tt := testLauncher(t)
	ran := false
	l.systemReboot = func() error { ran = true; return nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("reboot")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if l.pending.Peek() == nil {
		t.Fatal("restart did not ask for confirmation")
	}
	if l.confirmChoice.Peek() != 0 {
		t.Fatalf("default confirm choice = %d, want cancel", l.confirmChoice.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if ran {
		t.Fatal("Enter ran the action instead of the default Cancel")
	}
	if l.pending.Peek() != nil {
		t.Fatal("default Cancel did not close the confirmation")
	}
}

func TestViewSystemCancel(t *testing.T) {
	l, _, tt := testLauncher(t)
	power := false
	l.systemPoweroff = func() error { power = true; return nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("shutdown")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if l.pending.Peek() == nil {
		t.Fatal("shutdown did not ask for confirmation")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if l.pending.Peek() != nil {
		t.Fatal("Escape did not cancel")
	}
	if power {
		t.Fatal("shutdown ran after cancel")
	}
}

func TestVolumeMuteCommand(t *testing.T) {
	l, _, tt := testLauncher(t)
	muted := false
	l.volumeToggle = func() error {
		muted = !muted
		return nil
	}
	l.volumeStatus = func() (int, bool, error) { return 50, muted, nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("toggle mute")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !muted {
		t.Fatal("mute was not toggled")
	}
	if tt.HasText("Muted") {
		t.Fatalf("mute should dismiss, not toast: %v", tt.Texts())
	}
}

func TestVolumePresetCommand(t *testing.T) {
	l, _, tt := testLauncher(t)
	var set = -1
	l.volumeSet = func(percent int) error {
		set = percent
		return nil
	}
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("set volume to 25%")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if set != 25 {
		t.Fatalf("set = %d, want 25", set)
	}
	if tt.HasText("Volume 25%") {
		t.Fatalf("volume preset should dismiss, not toast: %v", tt.Texts())
	}
}

func TestVolumePrompt(t *testing.T) {
	l, _, tt := testLauncher(t)
	var set = -1
	l.volumeSet = func(percent int) error {
		set = percent
		return nil
	}
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("set volume")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !l.volumeOpen.Peek() {
		t.Fatal("set volume did not open the prompt")
	}
	if !tt.HasText("Set Volume") {
		t.Fatalf("no volume prompt: %v", tt.Texts())
	}
	if err := tt.Focus("Volume percentage"); err != nil {
		t.Fatal(err)
	}
	tt.Type("42")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if set != 42 {
		t.Fatalf("set = %d, want 42", set)
	}
	if l.volumeOpen.Peek() {
		t.Fatal("volume prompt stayed open")
	}
}

func TestBlurAction(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		inside, button, dragging bool
		want                     blurAction
	}{
		{"inside", true, false, false, blurRefocus},
		{"inside-drag", true, true, true, blurKeep},
		{"outside-click", false, true, false, blurHide},
		{"outside-no-click", false, false, false, blurKeep},
		{"outside-drag", false, true, true, blurHide},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := blurActionFor(tc.inside, tc.button, tc.dragging); got != tc.want {
				t.Fatalf("blurActionFor = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSquareWindowCorners(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	l.setSquareCorners(true)
	if !cfg.SquareCorners || l.metrics.radius != 0 {
		t.Fatalf("square: cfg=%v radius=%v", cfg.SquareCorners, l.metrics.radius)
	}
	l.setSquareCorners(false)
	if cfg.SquareCorners || l.metrics.radius <= 0 {
		t.Fatalf("rounded: cfg=%v radius=%v", cfg.SquareCorners, l.metrics.radius)
	}
}

func TestVolumePromptTabSelectsCancel(t *testing.T) {
	l, _, tt := testLauncher(t)
	set := -1
	l.volumeSet = func(percent int) error { set = percent; return nil }
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("set volume")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if err := tt.Focus("Volume percentage"); err != nil {
		t.Fatal(err)
	}
	tt.Type("42")
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	if l.volumeChoice.Peek() != 0 {
		t.Fatalf("volume choice = %d, want cancel after Tab", l.volumeChoice.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if l.volumeOpen.Peek() {
		t.Fatal("volume prompt stayed open after cancel")
	}
	if set != -1 {
		t.Fatalf("volume was set to %d after cancel", set)
	}
}

func TestViewSettingsSystemCard(t *testing.T) {
	l, _, _ := testLauncher(t)
	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "exit 0")
	writeFakeCommand(t, dir, "i3-msg", "exit 0")
	t.Setenv("PATH", dir)
	tt := settingsTester(t, l)
	if tt.HasText("Detected: systemd · systemd-logind · i3") {
		t.Fatal("power diagnostics should not be on the General tab")
	}
	if err := tt.Click("Debug"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, want := range []string{
		"System",
		"Detected: systemd · systemd-logind · i3",
		"Shut Down: systemd-logind via loginctl",
		"Restart: systemd-logind via loginctl",
		"Suspend: systemd-logind via loginctl",
		"Log Out: i3 via i3-msg",
		// i3 has no settings application, so the command is not offered.
		"System Settings: not offered",
	} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %v", want, tt.Texts())
		}
	}
}

func TestPowerConfirmShowsMethod(t *testing.T) {
	l, _, _ := testLauncher(t)
	dir := t.TempDir()
	writeFakeCommand(t, dir, "loginctl", "exit 0")
	t.Setenv("PATH", dir)
	for _, e := range l.entries.Peek() {
		if e.id != "cmd:restart" {
			continue
		}
		if err := e.run(); err != nil {
			t.Fatalf("restart command: %v", err)
		}
		req := l.pending.Peek()
		if req == nil {
			t.Fatal("no confirmation was raised")
		}
		if !strings.Contains(req.body, "Using systemd-logind via loginctl.") {
			t.Fatalf("confirmation body = %q, want the method named", req.body)
		}
		return
	}
	t.Fatal("the Restart command was not in the palette")
}
