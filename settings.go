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
				Style(s.FontSize(m.v(12)), s.TextColor(s.Hex("#FF9A9A")), s.MinHeight(m.v(16)))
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
		s.Background(s.RGBA(255, 255, 255, 0.04)),
		s.BorderWidth(m.v(1)), s.BorderColor(s.RGBA(255, 255, 255, 0.08)),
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
		s.Background(s.RGBA(255, 255, 255, 0.08)),
		s.Hover(s.Background(s.RGBA(255, 255, 255, 0.14))),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	).OnClick(fn)
	row.Children(func() {
		ui.Text(label).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
	})
	return row
}

func parseShortcut(accel string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(accel)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}
