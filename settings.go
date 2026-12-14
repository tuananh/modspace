package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openSettings opens Preferences in its own window. The palette is not a
// settings surface: it hides while the window is up.
func (l *launcher) openSettings() {
	l.openSettingsTab("general")
}

func (l *launcher) openSettingsTab(tab string) {
	if l.settingsOpen.Peek() {
		if l.settings != nil {
			l.settings.Show()
			l.settings.Focus()
		}
		return
	}
	if l.pending.Peek() != nil || l.volumeOpen.Peek() {
		return
	}
	l.menu.Set(menuNone)
	l.about.Set(false)
	l.hide()
	if tab == "" {
		tab = "general"
	}
	l.settingsTab.Set(tab)
	l.settingsOpen.Set(true)
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:     "modspace Preferences",
		Width:     900,
		Height:    600,
		MinWidth:  760,
		MinHeight: 520,
		Content:   ui.View(l.settingsWindow),
	})
	l.settings = w
	w.OnClosed(func() {
		l.settings = nil
		l.settingsOpen.Set(false)
	})
	w.Show()
	w.Focus()
}

func (l *launcher) closeSettings() {
	if l.settings != nil {
		l.settings.Close()
		return
	}
	l.settingsOpen.Set(false)
}

// settingsWindow is the Preferences window: a quiet sidebar, a section
// header, and a scrollable page of settings.
func (l *launcher) settingsWindow() {
	m := l.metrics
	ui.Dynamic(func() {
		l.themeRev.Get()
		if activeTheme.Dark {
			ui.Current().SetTheme(ui.DarkTheme())
		} else {
			ui.Current().SetTheme(ui.LightTheme())
		}
		l.settingsTab.Get()
		ui.Shortcut(0, ui.KeyEscape, l.closeSettings)
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(colors.panelBottom),
		).Children(func() {
			l.settingsSidebar(m)
			ui.Column().Style(
				s.Grow(1), s.Height(s.Fill),
				s.Background(colors.panelTop),
			).Children(func() {
				l.settingsHeader(m)
				ui.ScrollView().Style(
					s.Grow(1), s.Width(s.Fill),
					s.Padding(m.v(10), m.v(28)),
				).ScrollbarInsets(s.Pad(m.v(12), m.v(7), m.v(18), 0)).
					ScrollbarStyle(ui.ScrollbarStyle{
						TrackWidth: m.v(10), ThumbWidth: m.v(5), Radius: m.v(3),
						Thumb: colors.textTertiary, Hover: colors.textSecondary, Active: colors.textPrimary,
					}).
					Children(l.settingsContent)
			})
		})
	})
}

func (l *launcher) settingsSidebar(m paletteMetrics) {
	ui.Column().Style(
		s.Width(m.v(214)), s.Height(s.Fill),
		s.Padding(m.v(16), m.v(14)),
		s.Gap(m.v(6)),
		s.Background(colors.rowHover),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(m.v(10)), s.Padding(0, m.v(4), m.v(14), m.v(4))).Children(func() {
			l.bitmapIcon(modspaceAppIcon(), m.v(30))
			ui.Column().Style(s.Gap(m.v(1))).Children(func() {
				ui.Text(appName).Style(s.FontSize(m.v(13.5)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary))
				ui.Text("Preferences").Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
			})
		})
		ui.Text("SETTINGS").Style(
			s.FontSize(m.v(9.5)), s.FontWeight(s.Medium), s.TextColor(colors.textTertiary),
			s.Padding(0, m.v(8), m.v(3), m.v(8)),
		)
		l.settingsTabButton(m, "general", "General", glyphGear)
		l.settingsTabButton(m, "appearance", "Appearance", glyphSliders)
		l.settingsTabButton(m, "applications", "Applications", glyphGrid)
		l.settingsTabButton(m, "clipboard", "Clipboard", glyphClipboard)
		l.settingsTabButton(m, "ai", "AI", glyphSpark)
		l.settingsTabButton(m, "extensions", "Extensions", glyphGlobe)
		l.settingsTabButton(m, "data", "Data", glyphInfo)
		l.settingsTabButton(m, "debug", "Debug", glyphFlask)
		ui.Spacer()
		ui.Text(appName+" "+appVersion).Style(
			s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary),
			s.Padding(0, m.v(8)),
		)
	})
}

func (l *launcher) settingsTabButton(m paletteMetrics, id, label string, icon *ui.SVG) {
	active := l.settingsTab.Peek() == id
	row := ui.Row().Style(
		s.Height(m.v(34)), s.Width(s.Fill), s.Padding(0, m.v(9)), s.Radius(m.v(8)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(9)),
		s.Cursor(s.CursorPointer),
	)
	if active {
		row = row.Style(s.Background(colors.controlFill))
	} else {
		row = row.Style(s.Hover(s.Background(colors.controlFill)))
	}
	row.Role(ui.RoleButton).Label(label).Focusable().OnClick(func() {
		l.settingsTab.Set(id)
	})
	weight := s.Regular
	labelColor := colors.textSecondary
	if active {
		weight = s.Medium
		labelColor = colors.textPrimary
	}
	row.Children(func() {
		ui.Icon(icon).Style(s.Width(m.v(15)), s.Height(m.v(15)), s.TextColor(colors.textSecondary))
		ui.Text(label).Style(s.FontSize(m.v(12.5)), s.FontWeight(weight), s.TextColor(labelColor))
	})
}

func (l *launcher) settingsHeader(m paletteMetrics) {
	title, description := "General", "Shortcut and startup."
	switch l.settingsTab.Peek() {
	case "appearance":
		title, description = "Appearance", "Theme, glass, scale and window shape."
	case "applications":
		title, description = "Applications", "Installed applications and rescanning."
	case "clipboard":
		title, description = "Clipboard", "History limits and local storage."
	case "ai":
		title, description = "AI", "Connect Quick AI to an OpenAI-compatible endpoint."
	case "extensions":
		title, description = "Extensions", "Install and run Raycast extensions."
	case "data":
		title, description = "Data", "Configuration and local state."
	case "debug":
		title, description = "Debug", "What modspace detected on this machine."
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Height(m.v(72)), s.Padding(0, m.v(28)),
		s.Align(s.Center), s.Gap(m.v(16)),
		s.BorderWidth(0), s.BorderColor(colors.borderSoft),
	).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(m.v(3))).Children(func() {
			ui.Text(title).Style(s.FontSize(m.v(19)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary))
			ui.Text(description).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
		})
		settingsButton(m, "Done", l.closeSettings)
	})
}

func (l *launcher) settingsContent() {
	m := l.metrics
	switch l.settingsTab.Peek() {
	case "appearance":
		l.settingsAppearance(m)
	case "applications":
		l.settingsApplications(m)
	case "clipboard":
		l.settingsClipboard(m)
	case "ai":
		l.settingsAI(m)
	case "extensions":
		l.settingsExtensions(m)
	case "data":
		l.settingsData(m)
	case "debug":
		l.settingsSystemCard(m)
	default:
		l.settingsGeneral(m)
	}
}

func (l *launcher) settingsGeneral(m paletteMetrics) {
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "General", func() {
			settingsRow(m, "Show modspace", "The global shortcut that opens the palette from any app.", func() {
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
							status.Set("Could not register that shortcut: " + err.Error())
							shortcut.Set(parseShortcut(oldShortcut))
							_ = mygo.GlobalShortcut.Register(oldShortcut, l.toggle)
							l.shortcut = oldShortcut
							return
						}
						status.Set("")
					}).
					Label("Show modspace").
					Style(s.Width(m.v(196)))
			})
			l.settingsShortcutWarning(m, status)
			settingsRow(m, "Open at Login", "Start modspace quietly when you log in.", func() {
				ui.Switch(login, "").Label("Open at Login")
			})
		})
		ui.Text(func() string { return status.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
		).Label("Settings status")
		ui.Text("Shortcuts use Ctrl on Linux. Escape closes Preferences.").
			Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
	})
}

// settingsShortcutWarning explains why no global shortcut is available and
// gives users the compositor-binding fallback. It is reactive so Try Again
// updates the card without reopening Preferences.
func (l *launcher) settingsShortcutWarning(m paletteMetrics, status *ui.Signal[string]) {
	ui.Dynamic(func() {
		l.shortcutRev.Get()
		if l.shortcut != "" {
			return
		}
		if l.shortcutErr == "" {
			return
		}
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(m.v(9), m.v(10)), s.Gap(m.v(5)),
			s.Radius(m.v(8)), s.Background(s.Hex("#f5a6231a")),
			s.BorderWidth(m.v(1)), s.BorderColor(s.Hex("#f5a62340")),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(m.v(6))).Children(func() {
				ui.Icon(glyphInfo).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(s.Hex("#f5a623")))
				ui.Text("No global shortcut was registered.").Style(
					s.FontSize(m.v(11.5)), s.FontWeight(s.Medium), s.TextColor(s.Hex("#f5a623")),
				)
			})
			ui.Text(l.shortcutErr).Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.LineHeight(1.3))
			ui.Text("Bind this command in your desktop’s keyboard settings:").
				Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textSecondary))
			ui.Text("modspace --toggle").Style(
				s.Font("monospace"), s.FontSize(m.v(11)), s.TextColor(colors.textPrimary),
				s.Padding(m.v(3), m.v(7)), s.Radius(m.v(4)), s.Background(colors.controlFill),
			)
			ui.Row().Style(s.Gap(m.v(7)), s.AlignSelf(s.Start)).Children(func() {
				settingsButton(m, "Copy Command", func() {
					mygo.Clipboard.WriteText("modspace --toggle")
					status.Set("Command copied.")
				})
				settingsButton(m, "Try Again", func() {
					l.registerShortcut()
					if l.shortcut != "" {
						status.Set("Shortcut registered: " + l.shortcut)
					} else if l.shortcutErr != "" {
						status.Set("Still unavailable: " + l.shortcutErr)
					}
				})
			})
		})
	})
}

func (l *launcher) settingsAppearance(m paletteMetrics) {
	status := ui.NewSignal("")
	rounded := ui.NewSignal(!l.cfg.SquareCorners)
	ui.Watch(rounded.Get, func(on, prev bool) {
		if on == prev {
			return
		}
		l.setSquareCorners(!on)
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "Window", func() {
			settingsRow(m, "Interface Scale", "100% by default; set \"scale\" in the config file to enlarge the palette.", func() {
				ui.Text(fmt.Sprintf("%.0f%%", float64(m.scale)*100)).Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textTertiary))
			})
			settingsRow(m, "Rounded Corners", "Use the palette's 12-point rounded window corners on X11.", func() {
				ui.Switch(rounded, "").Label("Rounded window corners")
			})
		})
		settingsCard(m, "Theme", func() {
			settingsRow(m, "Theme", "Raycast theme JSON; applied instantly.", func() {
				l.themeSelect(m)
			})
			settingsRow(m, "Glass", "Liquid Glass over the surface and floating UI.", func() {
				l.glassSelect(m)
			})
			settingsRow(m, "Renderer", "GPU by default; CPU uses less memory. Applies after restart.", func() {
				l.rendererSelect(m, status)
			})
		})
		ui.Text(func() string { return status.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
		).Label("Appearance status")
	})
}

func (l *launcher) setSquareCorners(on bool) {
	if l.cfg.SquareCorners == on {
		return
	}
	l.cfg.SquareCorners = on
	_ = l.cfg.save()
	if on {
		l.metrics.radius = 0
	} else {
		l.metrics.radius = l.metrics.v(12)
	}
	l.look = newLook(l.metrics)
	l.themeRev.Update(func(n int) int { return n + 1 })
	if l.panel != nil {
		roundWindow(l.panel, l.metrics.radius)
	}
}

func (l *launcher) settingsAI(m paletteMetrics) {
	key := ui.NewSignal(l.cfg.AIKey)
	endpoint := ui.NewSignal(aiBaseURL(l.cfg))
	model := ui.NewSignal(aiModel(l.cfg))
	status := ui.NewSignal("")
	save := func() {
		l.cfg.AIKey = strings.TrimSpace(key.Peek())
		l.cfg.AIBaseURL = strings.TrimSpace(endpoint.Peek())
		_ = l.cfg.save()
	}
	field := func(sig *ui.Signal[string], password bool, placeholder string) {
		in := ui.TextInput(sig).Placeholder(placeholder)
		in.Style(
			s.Width(m.v(300)), s.Height(m.v(30)), s.Padding(0, m.v(9)),
			s.Radius(m.v(7)), s.Background(colors.controlFill),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
			s.FontSize(m.v(12)),
		)
		in.OnChange(save)
		if password {
			in.Password(true)
		}
	}
	ui.Watch(model.Get, func(id, prev string) {
		if id == prev {
			return
		}
		l.cfg.AIModel = id
		_ = l.cfg.save()
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "Connection", func() {
			settingsRow(m, "API key", "Stored only in ~/.config/modspace/config.json (mode 0600).", func() {
				field(key, true, "sk-…")
			})
			settingsRow(m, "Endpoint", "Any OpenAI-compatible API base URL.", func() {
				field(endpoint, false, defaultAIBaseURL)
			})
			settingsRow(m, "Default model", "Models are fetched from the endpoint and remembered.", func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(m.v(8))).Children(func() {
					sel := ui.SelectBase(model)
					sel.Trigger.Label("Default model").Style(
						s.Width(m.v(210)), s.Height(m.v(30)), s.Padding(0, m.v(10)),
						s.Radius(m.v(7)), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(6)),
						s.Background(colors.controlFill), s.Hover(s.Background(colors.controlHover)),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.Cursor(s.CursorPointer),
					).Children(func() {
						ui.Text(func() string { return model.Get() }).Style(
							s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary),
						)
						ui.Icon(glyphChevronDown).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary))
					})
					sel.Popup(func(panel ui.Element) {
						panel.Style(
							s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
							s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
							s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
						)
						current := model.Peek()
						for _, name := range aiModelList(l.cfg) {
							item := sel.Item(name).Label(name).Style(
								s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
								s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
								s.Hover(s.Background(colors.controlFill)),
							)
							item.Children(func() {
								ui.Text(name).Style(s.Grow(1), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary), s.SingleLine(true))
								if name == current {
									ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
								}
							})
						}
					})
					settingsButton(m, "Load Models", func() {
						save()
						l.loadAIModels(status, model)
					})
				})
			})
			ui.Text(func() string { return status.Get() }).Style(
				s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
			).Label("AI model status")
		})
		l.settingsAICommands(m)
		ui.Text("Quick AI sends the conversation text and API key only to this endpoint. Chat history stays on this device.").
			Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary), s.LineHeight(1.4))
	})
}

func (l *launcher) settingsPost(fn func()) {
	if l.settings == nil {
		return
	}
	l.settings.Update(fn)
}

func (l *launcher) loadAIModels(status *ui.Signal[string], model *ui.Signal[string]) {
	if strings.TrimSpace(l.cfg.AIKey) == "" {
		status.Set("Add an API key first.")
		return
	}
	status.Set("Loading models…")
	key, base := l.cfg.AIKey, aiBaseURL(l.cfg)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()
		models, err := fetchAIModels(ctx, base, key)
		l.settingsPost(func() {
			if err != nil {
				status.Set(err.Error())
				return
			}
			l.cfg.AIModels = append([]string(nil), models...)
			if !slices.Contains(models, model.Peek()) {
				model.Set(models[0])
				l.cfg.AIModel = models[0]
			}
			_ = l.cfg.save()
			status.Set(fmt.Sprintf("%d models loaded and saved", len(models)))
		})
	}()
}

func (l *launcher) settingsApplications(m paletteMetrics) {
	status := ui.NewSignal("")
	ui.Watch(l.loading.Get, func(loading, _ bool) {
		if !loading && strings.HasPrefix(status.Peek(), "Rescanning") {
			status.Set("")
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "Applications", func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(m.v(12))).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(m.v(3))).Children(func() {
					ui.Text("Installed apps").Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
					ui.Text(func() string {
						n := len(l.entries.Get()) - len(l.commands)
						commands := len(availableEntries(l.commands))
						return fmt.Sprintf("%d applications and %d commands", n, commands)
					}).Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
				})
				settingsButton(m, "Reload", func() {
					status.Set("Rescanning applications…")
					l.reloadApps(false)
				})
			})
		})
		ui.Text(func() string { return status.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
		)
	})
}

func (l *launcher) settingsClipboard(m paletteMetrics) {
	items := ui.NewSignal(strconv.Itoa(clipboardMaxItems(l.cfg)))
	kilobytes := ui.NewSignal(strconv.Itoa(clipboardMaxKB(l.cfg)))
	status := ui.NewSignal("")

	apply := func() {
		n, err := strconv.Atoi(strings.TrimSpace(items.Peek()))
		if err != nil || n < 1 || n > 1000 {
			status.Set("Entries must be between 1 and 1000.")
			return
		}
		kb, err := strconv.Atoi(strings.TrimSpace(kilobytes.Peek()))
		if err != nil || kb < 1 || kb > 10240 {
			status.Set("Text size must be between 1 and 10240 KB.")
			return
		}
		l.cfg.ClipboardMaxItems = n
		l.cfg.ClipboardMaxKB = kb
		if err := l.cfg.save(); err != nil {
			status.Set(err.Error())
			return
		}
		if len(l.clips) > n {
			l.clips = l.clips[:n]
			l.clipChosen.Set("")
			l.cleanupClipImages()
			_ = saveClipHistory(l.clips)
		}
		l.clipRev.Update(func(v int) int { return v + 1 })
		status.Set(fmt.Sprintf("Saved: %d entries, %d KB per text clip.", n, kb))
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "History", func() {
			settingsRow(m, "Maximum entries",
				"Keep between 1 and 1000 clips. Lowering this trims old entries immediately.",
				func() {
					in := ui.TextInput(items).OnSubmit(apply).Label("Maximum clipboard entries")
					in.Style(
						s.Width(m.v(110)), s.Height(m.v(30)), s.Padding(0, m.v(9)),
						s.Radius(m.v(7)), s.Background(colors.controlFill),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary),
					)
				})
			settingsRow(m, "Maximum text size",
				"Larger text is truncated. Between 1 and 10240 KB; images have a separate 8 MB limit.",
				func() {
					in := ui.TextInput(kilobytes).OnSubmit(apply).Label("Maximum clipboard text size in kilobytes")
					in.Style(
						s.Width(m.v(110)), s.Height(m.v(30)), s.Padding(0, m.v(9)),
						s.Radius(m.v(7)), s.Background(colors.controlFill),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary),
					)
				})
			ui.Row().Style(s.Align(s.Center), s.Gap(m.v(8))).Children(func() {
				settingsButton(m, "Apply Limits", apply)
				settingsButton(m, "Clear History", func() {
					l.clearClips()
					status.Set("Clipboard history cleared.")
				})
			})
		})
		ui.Dynamic(func() {
			l.clipRev.Get()
			ui.Text(fmt.Sprintf("%d clips currently stored.", len(l.clips))).
				Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
		})
		ui.Text(func() string { return status.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
		).Label("Clipboard settings status")
	})
}

func (l *launcher) settingsExtensions(m paletteMetrics) {
	enabled := ui.NewSignal(l.cfg.ExtensionsEnabled)
	urlInput := ui.NewSignal("")
	status := ui.NewSignal("")
	revision := ui.NewSignal(0)

	ui.Watch(enabled.Get, func(on, prev bool) {
		if on == prev {
			return
		}
		l.cfg.ExtensionsEnabled = on
		_ = l.cfg.save()
		if !on {
			l.closeExtensionPrototype()
			l.extRuntime = nil
			if l.extWorker != nil {
				l.extWorker.Close()
				l.extWorker = nil
			}
		}
		l.refreshExtensionCommands()
	})

	install := func() {
		raw := strings.TrimSpace(urlInput.Peek())
		if raw == "" {
			status.Set("Paste a Raycast Store URL first.")
			return
		}
		status.Set("Downloading and installing…")
		go func() {
			ext, err := installRaycastExtension(raw)
			if l.settings == nil {
				return
			}
			l.settings.Update(func() {
				if err != nil {
					status.Set(err.Error())
					return
				}
				l.cfg.installExtension(ext)
				if l.cfg.ExtensionsEnabled {
					l.refreshExtensionCommands()
				}
				revision.Update(func(n int) int { return n + 1 })
				status.Set("Installed " + ext.Name + ". " + map[bool]string{true: "Extensions are enabled.", false: "Enable extensions to use it."}[l.cfg.ExtensionsEnabled])
			})
		}()
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
		settingsCard(m, "Extension System", func() {
			settingsRow(m, "Enable Extensions", "Off by default; installed extensions become launcher commands.", func() {
				ui.Switch(enabled, "").Label("Enable Extensions")
			})
			warning := s.Hex("#f5a623")
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(m.v(9), m.v(10)),
				s.Radius(m.v(8)), s.Background(s.Hex("#f5a6231a")),
				s.BorderWidth(m.v(1)), s.BorderColor(s.Hex("#f5a62340")),
				s.Align(s.Center), s.Gap(m.v(8)),
			).Children(func() {
				ui.Icon(glyphFlask).Style(s.Width(m.v(17)), s.Height(m.v(17)), s.TextColor(warning), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
					ui.Text("Experimental").Style(s.FontSize(m.v(11.5)), s.FontWeight(s.Semibold), s.TextColor(warning))
					ui.Text("Some Raycast APIs and Forms are not supported yet.").
						Style(s.FontSize(m.v(11)), s.TextColor(colors.textSecondary))
				})
			})
		})
		settingsCard(m, "Install from URL", func() {
			settingsRow(m, "Raycast Store URL", "Example: https://www.raycast.com/author/extension", func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(m.v(8))).Children(func() {
					in := ui.TextInput(urlInput).
						Placeholder("https://www.raycast.com/author/extension").
						Label("Raycast Store URL")
					in.Style(
						s.Width(m.v(360)), s.Height(m.v(30)), s.Padding(0, m.v(9)),
						s.Radius(m.v(7)), s.Background(colors.controlFill),
						s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
						s.FontSize(m.v(12)),
					)
					settingsButton(m, "Install", install)
				})
			})
			ui.Text(func() string { return status.Get() }).Style(
				s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
			)
		})
		settingsCard(m, "Installed", func() {
			ui.Dynamic(func() {
				revision.Get()
				exts := l.cfg.Extensions
				if len(exts) == 0 {
					ui.Text("No extensions installed.").Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
					return
				}
				for _, ext := range exts {
					ext := ext
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(m.v(10)), s.Padding(m.v(5), 0)).Children(func() {
						ui.Icon(glyphGlobe).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
						ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
							ui.Text(ext.Name).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
							ui.Text(ext.URL).Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.SingleLine(true))
						})
						settingsButton(m, "Remove", func() {
							l.cfg.removeExtension(ext.Slug)
							_ = os.RemoveAll(ext.Dir)
							if l.extRuntime != nil {
								l.closeExtensionPrototype()
								l.extRuntime = nil
							}
							if l.extWorker != nil {
								l.extWorker.Close()
								l.extWorker = nil
							}
							l.refreshExtensionCommands()
							revision.Update(func(n int) int { return n + 1 })
						})
					})
				}
			})
		})
		ui.Text("Extensions are downloaded prebuilt from the Raycast Store.").
			Style(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary))
	})
}

func (l *launcher) refreshExtensionCommands() {
	l.commands = l.commandEntries()
	l.reloadApps(false)
}

func (l *launcher) settingsData(m paletteMetrics) {
	status := ui.NewSignal("")
	ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(14))).Children(func() {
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
				settingsButton(m, "Quit modspace", func() { mygo.App.Quit() })
			})
		})
		ui.Text(func() string { return status.Get() }).Style(
			s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.MinHeight(m.v(16)),
		)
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

// settingsSystemCard shows what modspace detected for powering the machine
// and ending the session, and the method each action will use first, so the
// choice is visible before it matters.
func (l *launcher) settingsSystemCard(m paletteMetrics) {
	stack := l.power()
	line := func(text string) {
		ui.Text(text).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
	}
	settingsCard(m, "System", func() {
		line("Detected: " + stack.describe())
		line("Shut Down: " + methodOrUnavailable(l.powerMethod(powerOffKind)))
		line("Restart: " + methodOrUnavailable(l.powerMethod(powerRestartKind)))
		line("Suspend: " + methodOrUnavailable(l.powerMethod(powerSuspendKind)))
		line("Log Out: " + methodOrUnavailable(l.logoutMethod()))
		line("System Settings: " + l.systemSettingsText())
	})
}

// methodOrUnavailable names what an action lacks when no method is installed.
func methodOrUnavailable(method string) string {
	if method == "" {
		return "not available"
	}
	return method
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

// themeSelect is the compact theme dropdown in Preferences.
func (l *launcher) themeSelect(m paletteMetrics) {
	choice := ui.NewSignal(activeTheme.ID)
	sel := ui.SelectBase(choice)
	sel.Trigger.Label("Theme").Style(
		s.Width(m.v(196)), s.Height(m.v(30)),
		s.Padding(0, m.v(10)), s.Radius(m.v(7)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(6)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(func() string {
			if th, ok := themeByID(choice.Get()); ok {
				return th.Name
			}
			return choice.Get()
		}).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, th := range themeCatalog {
			item := sel.Item(th.ID).Label(th.Name).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(7)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(7)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				for _, swatch := range []s.Color{th.colors.panelTop, th.colors.accent, th.colors.textPrimary} {
					ui.Box().Style(
						s.Width(m.v(9)), s.Height(m.v(9)), s.Radius(m.v(3)),
						s.Background(swatch),
						s.BorderWidth(1), s.BorderColor(colors.tileBorder),
					)
				}
				ui.Text(th.Name).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if activeTheme.ID == th.ID {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
	ui.Watch(choice.Get, func(id, prev string) {
		if id != prev {
			l.applyTheme(id)
		}
	})
}

// glassSelect is the compact Liquid Glass level dropdown.
func (l *launcher) glassSelect(m paletteMetrics) {
	choice := ui.NewSignal(glassLevelID(parseGlassLevel(l.cfg.Glass)))
	sel := ui.SelectBase(choice)
	sel.Trigger.Label("Glass").Style(
		s.Width(m.v(196)), s.Height(m.v(30)),
		s.Padding(0, m.v(10)), s.Radius(m.v(7)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(6)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(func() string { return glassLevelLabel(parseGlassLevel(choice.Get())) }).
			Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, level := range glassLevels {
			item := sel.Item(level.id).Label(level.label).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(level.label).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if parseGlassLevel(level.id) == parseGlassLevel(choice.Peek()) {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
	ui.Watch(choice.Get, func(id, prev string) {
		if id != prev {
			l.applyGlassLevel(id)
		}
	})
}

// rendererSelect is the GPU / CPU renderer dropdown. The renderer is chosen
// before GTK starts, so a change takes effect when modspace restarts.
func (l *launcher) rendererSelect(m paletteMetrics, status *ui.Signal[string]) {
	choice := ui.NewSignal(parseRenderer(l.cfg.Renderer))
	sel := ui.SelectBase(choice)
	sel.Trigger.Label("Renderer").Style(
		s.Width(m.v(196)), s.Height(m.v(30)),
		s.Padding(0, m.v(10)), s.Radius(m.v(7)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(6)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
		s.Cursor(s.CursorPointer),
	).Children(func() {
		ui.Text(func() string { return rendererLabel(choice.Get()) }).
			Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, mode := range rendererModes {
			item := sel.Item(mode.id).Label(mode.description).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(mode.description).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if parseRenderer(mode.id) == parseRenderer(choice.Peek()) {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
	ui.Watch(choice.Get, func(id, _ string) {
		mode := parseRenderer(id)
		if mode == parseRenderer(l.cfg.Renderer) {
			return
		}
		l.cfg.Renderer = mode
		_ = l.cfg.save()
		msg := "Restart modspace to apply the renderer."
		status.Set(msg)
		l.after(4*time.Second, func() {
			if status.Peek() == msg {
				status.Set("")
			}
		})
	})
}

// applyGlassLevel saves the level and rebuilds the glass materials.
func (l *launcher) applyGlassLevel(id string) {
	level := parseGlassLevel(id)
	if glassLevelID(parseGlassLevel(l.cfg.Glass)) == glassLevelID(level) {
		return
	}
	l.cfg.Glass = glassLevelID(level)
	_ = l.cfg.save()
	l.rebuildAppearance()
}

// rebuildAppearance rebuilds every style in place for a theme or glass change.
func (l *launcher) rebuildAppearance() {
	l.look = newLook(l.metrics)
	l.themeRev.Update(func(n int) int { return n + 1 })
	l.after(40*time.Millisecond, func() {
		if l.panel == nil || !l.panel.IsVisible() {
			return
		}
		l.panel.Update(func() {
			l.panel.Focus()
			if !l.settingsOpen.Peek() && l.input.Valid() {
				l.input.Focus()
			}
		})
	})
}

// applyTheme saves a theme and rebuilds the palette in place.
func (l *launcher) applyTheme(id string) {
	if id == "" || id == activeTheme.ID {
		return
	}
	th, ok := themeByID(id)
	if !ok {
		return
	}
	l.cfg.Theme = id
	_ = l.cfg.save()
	activeTheme = th
	colors = th.colors
	if l.setSystemTheme != nil {
		l.setSystemTheme(th.Dark)
	}
	l.rebuildAppearance()
}

func parseShortcut(accel string) ui.KeyShortcut {
	k, err := ui.ParseKeyShortcut(accel)
	if err != nil {
		return ui.KeyShortcut{}
	}
	return k
}
