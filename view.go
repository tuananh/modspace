package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// menuOverlay draws the Actions or Options menu above the palette, with a
// transparent click-catcher behind it.
func (l *launcher) menuOverlay() {
	ui.Dynamic(func() {
		kind := l.menu.Get()
		if kind == menuNone {
			return
		}
		m := l.metrics
		fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
		ui.Box().Style(fill).OnClick(func() { l.menu.Set(menuNone) })

		place := s.Of(s.Position(s.Absolute), s.Bottom(m.footerHeight+m.footerInset+m.v(8)))
		if kind == menuActions {
			place = s.Of(place, s.Right(m.footerInset))
		} else {
			place = s.Of(place, s.Left(m.footerInset))
		}
		panel := ui.Column().Style(l.look.menuPanel, place)
		panel = l.glassify(panel, false)
		panel.Children(func() {
			for i, item := range l.menuItems {
				l.menuRow(i, item)
			}
		})
	})
}

// menuRow is one row of an open menu.
func (l *launcher) menuRow(i int, item menuItem) {
	m := l.metrics
	row := ui.Row().Style(s.Of(
		l.look.menuRow,
		s.Hover(l.look.menuHover),
		s.When(func() bool { return l.menuIndex.Get() == i }, l.look.menuHover),
		s.When(func() bool { return item.disabled }, s.Opacity(0.4)),
	))
	if !item.disabled {
		row = row.OnClick(func() { l.runMenu(i) })
	}
	row.Children(func() {
		if item.glyph != nil {
			ui.Icon(item.glyph).Style(s.Width(m.v(15)), s.Height(m.v(15)), s.NoShrink(true), s.TextColor(colors.textSecondary))
		}
		ui.Text(item.label).Style(l.look.menuText)
		if item.checked {
			ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textPrimary))
		} else if item.shortcut != "" {
			ui.Text(item.shortcut).Style(l.look.menuKey)
		}
	})
}

// aboutOverlay is modspace's own about card, drawn in the palette rather than in
// a system alert, in the palette itself.
func (l *launcher) aboutOverlay() {
	m := l.metrics
	fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	ui.Box().Style(fill, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Box().Style(fill, s.Background(colors.overlay)).OnClick(func() { l.about.Set(false) })
		card := ui.Column().Style(
			s.Width(m.v(410)),
			s.Padding(m.v(24)), s.Gap(m.v(12)),
			s.Radius(m.v(20)),
			s.Align(s.Center),
			s.Background(colors.card),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.cardBorder),
			s.Shadow(s.BoxShadow{Y: m.v(16), Blur: m.v(48), Color: colors.shadow}),
		)
		card = l.glassify(card, false)
		card.Children(func() {
			l.iconTile(glyphSearch, tintBlue, m.v(56)).Style(s.AlignSelf(s.Center))
			ui.Text(appName).Style(s.FontSize(m.v(22)), s.FontWeight(s.Bold), s.TextColor(colors.textPrimary), s.AlignSelf(s.Center))
			ui.Text("Version "+appVersion).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary), s.AlignSelf(s.Center))
			ui.Text("Emoji data © Unicode, Inc. / CLDR").Style(s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary), s.AlignSelf(s.Center))
			ui.Text("A dead simple app launcher for Linux.").
				Style(s.FontSize(m.v(13)), s.TextColor(colors.textSecondary), s.TextAlign(s.Center), s.LineHeight(1.4), s.Padding(0, m.v(4)))
			ui.Row().Style(s.Gap(m.v(8)), s.Align(s.Center), s.Justify(s.Center), s.Padding(m.v(6), 0)).Children(func() {
				ui.Icon(glyphKeyboard).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
				ui.Text("Show modspace").Style(s.FontSize(m.v(12.5)), s.TextColor(colors.textSecondary))
				ui.Text(l.shortcut).Style(l.look.keyCap, s.Padding(0, m.v(6)))
			})
			ui.Row().Style(
				s.Height(m.v(32)), s.Padding(0, m.v(18)), s.Radius(m.v(8)),
				s.Background(colors.primary), s.Hover(s.Background(colors.primaryHover)),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer), s.AlignSelf(s.Center),
			).OnClick(func() { l.about.Set(false) }).Children(func() {
				ui.Text("Close").Style(s.FontSize(m.v(13)), s.FontWeight(s.Medium), s.TextColor(colors.onPrimary))
			})
		})
	})
}

// volumeOverlay asks for an exact volume percentage.
func (l *launcher) volumeOverlay() {
	m := l.metrics
	fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	ui.Box().Style(fill, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Box().Style(fill, s.Background(colors.overlay)).OnClick(l.closeVolumePrompt)
		card := ui.Column().Style(
			s.Width(m.v(360)),
			s.Padding(m.v(22)), s.Gap(m.v(11)),
			s.Radius(m.v(20)),
			s.Align(s.Center),
			s.Background(colors.card),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.cardBorder),
			s.Shadow(s.BoxShadow{Y: m.v(16), Blur: m.v(48), Color: colors.shadow}),
		)
		card = l.glassify(card, false)
		card.Children(func() {
			l.iconTile(glyphVolume, tintSky, m.v(46)).Style(s.AlignSelf(s.Center))
			ui.Text("Set Volume").Style(
				s.FontSize(m.v(18)), s.FontWeight(s.Semibold),
				s.TextColor(colors.textPrimary), s.TextAlign(s.Center),
			)
			ui.Text("Enter a percentage from 0 to 100.").Style(
				s.FontSize(m.v(13)), s.TextColor(colors.textSecondary),
				s.TextAlign(s.Center), s.LineHeight(1.4),
			)
			l.volumeInput = ui.TextInput(l.volumeDraft).
				Placeholder("0–100").
				OnSubmit(l.volumeSelected).
				OnTextKey(l.volumeTextKey).
				Label("Volume percentage").
				Style(
					s.Width(m.v(140)), s.Height(m.v(38)),
					s.Padding(0, m.v(12)), s.Radius(m.v(9)),
					s.AlignSelf(s.Center),
					s.Background(colors.controlFill),
					s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
					s.FontSize(m.v(16)), s.TextColor(colors.textPrimary),
					s.TextAlign(s.Center),
				)
			ui.Dynamic(func() {
				selected := l.volumeChoice.Get()
				ui.Row().Style(s.Gap(m.v(10)), s.Justify(s.Center), s.Align(s.Center), s.Padding(m.v(6), 0)).Children(func() {
					l.confirmButton("Cancel", false, false, selected == 0, l.closeVolumePrompt)
					l.confirmButton("Set", true, false, selected == 1, l.applyVolumePrompt)
				})
			})
		})
	})
}

// confirmOverlay asks before a command ends the session.
func (l *launcher) confirmOverlay() {
	m := l.metrics
	req := l.pending.Peek()
	if req == nil {
		return
	}
	fill := s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
	ui.Box().Style(fill, s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Box().Style(fill, s.Background(colors.overlay)).OnClick(l.cancelPending)
		card := ui.Column().Style(
			s.Width(m.v(392)),
			s.Padding(m.v(22)), s.Gap(m.v(11)),
			s.Radius(m.v(20)),
			s.Align(s.Center),
			s.Background(colors.card),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.cardBorder),
			s.Shadow(s.BoxShadow{Y: m.v(16), Blur: m.v(48), Color: colors.shadow}),
		)
		card = l.glassify(card, false)
		card.Children(func() {
			l.iconTile(req.glyph, req.tint, m.v(46)).Style(s.AlignSelf(s.Center))
			ui.Text(req.title).Style(
				s.FontSize(m.v(18)), s.FontWeight(s.Semibold),
				s.TextColor(colors.textPrimary), s.TextAlign(s.Center),
			)
			ui.Text(req.body).Style(
				s.FontSize(m.v(13)), s.TextColor(colors.textSecondary),
				s.TextAlign(s.Center), s.LineHeight(1.4),
				s.Padding(0, m.v(4)),
			)
			ui.Dynamic(func() {
				selected := l.confirmChoice.Get()
				ui.Row().Style(s.Gap(m.v(10)), s.Justify(s.Center), s.Align(s.Center), s.Padding(m.v(6), 0)).Children(func() {
					l.confirmButton("Cancel", false, false, selected == 0, l.cancelPending)
					l.confirmButton(req.action, true, req.destructive, selected == 1, l.confirmPending)
				})
			})
		})
	})
}

// confirmButton draws one button of a confirmation card.
func (l *launcher) confirmButton(label string, primary, destructive, selected bool, fn func()) ui.Element {
	m := l.metrics
	bg, hover, ink := colors.controlFill, colors.controlHover, colors.textPrimary
	if primary {
		bg, hover, ink = colors.primary, colors.primaryHover, colors.onPrimary
	}
	if destructive {
		bg, hover, ink = colors.danger, colors.dangerHover, colors.white
	}
	row := ui.Row().Style(
		s.Height(m.v(32)), s.Padding(0, m.v(16)), s.Radius(m.v(8)),
		s.Background(bg), s.Hover(s.Background(hover)),
		s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
	)
	if selected {
		row = row.Style(s.BorderWidth(m.v(2)), s.BorderColor(colors.textPrimary))
	}
	row.OnClick(fn)
	row.Children(func() {
		ui.Text(label).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(ink))
	})
	return row
}

// toastOverlay is the transient message pill above the footer.
func (l *launcher) toastOverlay() {
	m := l.metrics
	ui.Dynamic(func() {
		t := l.toastMsg.Get()
		if t == nil {
			return
		}
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(0), s.Right(0),
			s.Bottom(m.footerHeight+m.footerInset+m.v(12)),
			s.Height(m.v(34)),
			s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			pill := ui.Row().Style(
				s.Height(m.v(34)), s.Padding(0, m.v(14)), s.Radius(m.v(17)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Background(colors.menu),
				s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
				s.Shadow(s.BoxShadow{Y: m.v(6), Blur: m.v(18), Color: colors.shadow}),
			)
			pill = l.glassify(pill, false)
			pill.Children(func() {
				switch t.tone {
				case toastSuccess:
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				case toastError:
					ui.Icon(glyphClose).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.danger))
				default:
					ui.Icon(glyphInfo).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.textSecondary))
				}
				ui.Text(t.text).Style(s.FontSize(m.v(12.5)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary), s.SingleLine(true))
			})
		})
	})
}
