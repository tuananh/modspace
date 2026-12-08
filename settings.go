package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openSettings shows Cue's preferences inside the palette itself. It is a
// screen of the panel rather than a second window:
// one palette, one place to come back from.
func (l *launcher) openSettings() {
	if l.settingsOpen.Peek() || l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	l.menu.Set(menuNone)
	l.about.Set(false)
	if l.panel != nil && !l.panel.IsVisible() {
		l.show()
	}
	l.settingsOpen.Set(true)
	l.refocus()
}

func (l *launcher) closeSettings() {
	l.settingsOpen.Set(false)
	l.refocus()
}

// refocus keeps the panel key while its content is rebuilt for a mode
// change; a focus drop there would otherwise blur and hide the palette.
func (l *launcher) refocus() {
	l.shownAt = time.Now()
	if l.panel == nil {
		return
	}
	l.after(10*time.Millisecond, func() {
		l.panel.Update(func() {
			if !l.panel.IsVisible() {
				return
			}
			l.panel.Focus()
			if !l.settingsOpen.Peek() {
				l.input.Focus()
			}
		})
	})
}

// settingsView is the Preferences screen: the shortcut, login, the app
// list's refresh, and the config file.
func (l *launcher) settingsView() {
	m := l.metrics
	login := ui.NewSignal(l.openAtLogin())
	status := ui.NewSignal("")
	shortcut := ui.NewSignal(parseShortcut(l.cfg.Shortcut))
	ui.Watch(l.loading.Get, func(loading, _ bool) {
		if !loading && strings.HasPrefix(status.Peek(), "Rescanning") {
			status.Set("")
		}
	})

	ui.Watch(login.Get, func(on, prev bool) {
		if on == prev {
			return
		}
		if err := l.setOpenAtLogin(on); err != nil {
			status.Set(err.Error())
			login.Set(prev)
			return
		}
		status.Set("")
	})

	var oldShortcut string
	ui.ScrollView().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(m.v(16), m.v(24)),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(11))).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(m.v(10))).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
					ui.Text("Preferences").Style(s.FontSize(m.v(21)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary))
					ui.Text(appName+" "+appVersion+" · a fast Linux launcher").
						Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
				})
				settingsButton(m, "Done", l.closeSettings)
			})

			settingsCard(m, "General", func() {
				settingsRow(m, "Show Cue", "The global shortcut that opens the palette from any app.", func() {
					ui.ShortcutRecorder(shortcut).
						OnRecording(func(on bool) {
							if on {
								oldShortcut = l.shortcut
								if oldShortcut != "" {
									mygo.GlobalShortcut.Unregister(oldShortcut)
								}
								return
							}
							accel := shortcut.Peek().Accelerator()
							if accel == "" || accel == oldShortcut {
								if oldShortcut != "" {
									_ = mygo.GlobalShortcut.Register(oldShortcut, l.toggle)
									l.shortcut = oldShortcut
								}
								return
							}
							if err := l.setShortcut(accel); err != nil {
								status.Set("That shortcut is already taken — try another.")
								shortcut.Set(parseShortcut(oldShortcut))
								_ = mygo.GlobalShortcut.Register(oldShortcut, l.toggle)
								l.shortcut = oldShortcut
								return
							}
							status.Set("")
						}).
						Label("Show Cue").
						Style(s.Width(m.v(196)))
				})
				settingsRow(m, "Open at Login", "Start Cue quietly when you log in.", func() {
					ui.Switch(login, "").Label("Open at Login")
				})
				settingsRow(m, "Interface Scale", "100% by default; set \"scale\" in the config file to enlarge the palette.", func() {
					ui.Text(fmt.Sprintf("%.0f%%", float64(m.scale)*100)).Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textTertiary))
				})
			})

			settingsCard(m, "Theme", func() {
				for _, th := range themeCatalog {
					l.themeRow(m, th)
				}
				ui.Text("Themes are JSON. Add your own in ~/.config/cue/themes.").
					Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
				ui.Text("Cue restarts to apply a theme.").
					Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
			})

			settingsCard(m, "Applications", func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(m.v(12))).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(m.v(3))).Children(func() {
						ui.Text("Installed apps").Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
						ui.Text(func() string {
							n := len(l.entries.Get()) - len(l.commands)
							return fmt.Sprintf("%d applications and %d commands", n, len(l.commands))
						}).Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
					})
					settingsButton(m, "Reload", func() {
						status.Set("Rescanning applications…")
						l.reloadApps(false)
					})
				})
			})

			settingsCard(m, "Data", func() {
				ui.Row().Style(s.Gap(m.v(10))).Children(func() {
					settingsButton(m, "Open Config File", func() {
						_ = l.cfg.save()
						if err := mygo.Shell.OpenPath(l.cfg.path); err != nil {
							status.Set(err.Error())
						}
					})
					settingsButton(m, "Reset Usage", func() {
						l.cfg.Usage = map[string]usage{}
						_ = l.cfg.save()
						l.usageRev.Update(func(n int) int { return n + 1 })
						status.Set("Learned usage was cleared.")
					})
					settingsButton(m, "Quit Cue", func() { mygo.App.Quit() })
				})
			})

			ui.Text(func() string { return status.Get() }).
				Style(s.FontSize(m.v(12)), s.TextColor(colors.danger), s.MinHeight(m.v(16)))
			ui.Text("Shortcuts use Ctrl on Linux. Escape closes Preferences.").
				Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
		})
	})
}

// settingsCard is a titled group of settings rows.
func settingsCard(m paletteMetrics, title string, body func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Padding(m.v(12)), s.Gap(m.v(10)),
		s.Radius(m.v(12)),
		s.Background(colors.rowHover),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
	).Children(func() {
		ui.Text(title).Style(s.FontSize(m.v(11)), s.FontWeight(s.Medium), s.TextColor(colors.textTertiary))
		body()
	})
}

// settingsRow lays out a label and its control, with an optional hint.
func settingsRow(m paletteMetrics, title, hint string, control func()) {
	ui.Row().Style(s.Align(s.Center), s.Gap(m.v(16))).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(m.v(2))).Children(func() {
			ui.Text(title).Style(s.FontSize(m.v(13)), s.TextColor(colors.textPrimary))
			if hint != "" {
				ui.Text(hint).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
			}
		})
		control()
	})
}

// settingsButton is a small quiet button for the settings screen.
func settingsButton(m paletteMetrics, label string, fn func()) ui.Element {
	row := ui.Row().Style(
		s.Height(m.v(30)), s.Padding(0, m.v(12)), s.Radius(m.v(7)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	).OnClick(fn)
	row.Children(func() {
		ui.Text(label).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
	})
	return row
}

// themeRow is one selectable theme in Preferences.
func (l *launcher) themeRow(m paletteMetrics, th theme) {
	selected := th.ID == activeTheme.ID
	attrs := []s.Attr{
		s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(6)), s.Radius(m.v(7)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(colors.controlFill)),
	}
	if selected {
		attrs = append(attrs, s.Background(colors.selection))
	}
	ui.Row().Style(s.Of(attrs...)).OnClick(func() { l.applyTheme(th.ID) }).Children(func() {
		for _, swatch := range []s.Color{th.colors.panelTop, th.colors.accent, th.colors.textPrimary} {
			ui.Box().Style(
				s.Width(m.v(10)), s.Height(m.v(10)), s.Radius(m.v(3)),
				s.Background(swatch),
				s.BorderWidth(1), s.BorderColor(colors.tileBorder),
			)
		}
		ui.Text(th.Name).Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary), s.Grow(1), s.SingleLine(true))
		if selected {
			ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
		}
	})
}

// applyTheme saves a theme and restarts Cue so every style is built again.
func (l *launcher) applyTheme(id string) {
	if id == "" || id == activeTheme.ID {
		return
	}
	l.cfg.Theme = id
	_ = l.cfg.save()
	if l.relaunch != nil {
		l.relaunch()
	}
}

func parseShortcut(accel string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(accel)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}
