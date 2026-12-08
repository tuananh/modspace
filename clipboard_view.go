package main

import (
	"fmt"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var clipFilters = []struct {
	id    string
	label string
}{
	{"", "All Types"},
	{"text", "Text"},
	{"link", "Links"},
	{"color", "Colors"},
	{"files", "Files"},
	{"image", "Images"},
}

func clipFilterLabel(id string) string {
	for _, f := range clipFilters {
		if f.id == id {
			return f.label
		}
	}
	return "All Types"
}

func (l *launcher) openClipboard() {
	l.clipOpen.Set(true)
	l.emojiOpen.Set(false)
	l.clipFilter.Set("")
	l.query.Set("")
	l.clipChosen.Set("")
	l.landClipboard()
	l.scroll.ScrollTo(0, 0)
	l.input.Focus()
}

func (l *launcher) closeClipboard() {
	l.clipOpen.Set(false)
	l.query.Set("")
	l.land()
	l.input.Focus()
}

func (l *launcher) filteredClips() []clipItem {
	return filterClips(l.clips, l.query.Peek(), clipKind(l.clipFilter.Peek()))
}

func (l *launcher) landClipboard() {
	if !l.clipOpen.Peek() {
		return
	}
	items := l.filteredClips()
	if len(items) == 0 {
		l.clipChosen.Set("")
		return
	}
	for _, item := range items {
		if item.ID == l.clipChosen.Peek() {
			return
		}
	}
	l.clipChosen.Set(items[0].ID)
}

func (l *launcher) chosenClip() (clipItem, bool) {
	id := l.clipChosen.Peek()
	if id == "" {
		return clipItem{}, false
	}
	for _, item := range l.clips {
		if item.ID == id {
			return item, true
		}
	}
	return clipItem{}, false
}

func (l *launcher) moveClipboard(by int) {
	items := l.filteredClips()
	if len(items) == 0 {
		return
	}
	idx := 0
	for i, item := range items {
		if item.ID == l.clipChosen.Peek() {
			idx = i
			break
		}
	}
	idx = max(0, min(idx+by, len(items)-1))
	l.clipChosen.Set(items[idx].ID)
	if el, ok := l.clipEls[items[idx].ID]; ok {
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
	}
}

func (l *launcher) copyChosenClip() {
	item, ok := l.chosenClip()
	if !ok {
		return
	}
	l.copyClip(item)
}

func (l *launcher) clipboardActionMenu() []menuItem {
	item, ok := l.chosenClip()
	if !ok {
		return []menuItem{
			{label: "Clear Clipboard History", glyph: glyphClose, run: l.clearClips},
		}
	}
	return []menuItem{
		{label: "Copy to Clipboard", shortcut: "↵", glyph: glyphCopy, run: func() { l.copyClip(item) }},
		{label: "Clear Clipboard History", glyph: glyphClose, run: l.clearClips},
	}
}

// clipFilterSelect is the type filter in the clipboard header.
func (l *launcher) clipFilterSelect() {
	m := l.metrics
	sel := ui.SelectBase(l.clipFilter)
	sel.Trigger.Label("Clipboard type").Style(
		s.Width(m.v(140)), s.Height(m.v(26)),
		s.Padding(0, m.v(9)), s.Radius(m.v(13)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(5)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Icon(glyphList).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.NoShrink(true), s.TextColor(colors.textTertiary))
		ui.Text(func() string { return clipFilterLabel(l.clipFilter.Get()) }).
			Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, f := range clipFilters {
			item := sel.Item(f.id).Label(f.label).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(f.label).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if l.clipFilter.Peek() == f.id {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
}

// clipboardContent draws the two-pane history browser.
func (l *launcher) clipboardContent() {
	m := l.metrics
	ui.Dynamic(func() {
		l.clipRev.Get()
		l.query.Get()
		l.clipFilter.Get()
		l.clipChosen.Get()
		l.clipEls = map[string]ui.Element{}
		items := l.filteredClips()

		ui.Row().Style(
			s.Position(s.Absolute),
			s.Top(m.headerTop+m.headerHeight),
			s.Left(m.listPadX), s.Right(m.listPadX),
			s.Bottom(m.footerHeight+m.footerInset),
			s.Gap(m.v(12)),
		).Children(func() {
			// Left: the history list.
			ui.ScrollView().Style(
				s.Width(m.v(330)), s.Height(s.Fill),
				s.Padding(0, m.v(2)),
			).ScrollbarInsets(s.Pad(m.v(4), m.v(5), m.v(4), 0)).
				ScrollbarStyle(ui.ScrollbarStyle{
					TrackWidth: m.v(9), ThumbWidth: m.v(4), Radius: m.v(2),
					Thumb: colors.textTertiary, Hover: colors.textSecondary, Active: colors.textPrimary,
				}).
				TrackScroll(l.scroll).
				Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						if len(items) == 0 {
							l.emptyClipboard()
							return
						}
						lastDay := ""
						for _, item := range items {
							day := clipDayLabel(item.CopiedAt)
							if day != lastDay {
								lastDay = day
								ui.Text(day).Style(l.look.section)
							}
							l.clipRow(item)
						}
						ui.Spacer().Style(s.Height(m.v(12)))
					})
				})

			ui.Box().Style(s.Width(m.v(1)), s.Height(s.Fill), s.Background(colors.borderSoft))

			// Right: the selected item's preview and metadata.
			ui.Column().Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
				if item, ok := l.chosenClip(); ok {
					l.clipPreviewCard(item)
					l.clipInfo(item)
				} else {
					ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(6))).Children(func() {
						l.iconTile(glyphClipboard, tintIndigo, m.v(38))
						ui.Text("Clipboard History").Style(s.FontSize(m.v(14)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary))
						ui.Text("Copy something to see it here.").Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
					})
				}
			})
		})
	})
}

func (l *launcher) emptyClipboard() {
	m := l.metrics
	ui.Column().Style(s.Padding(m.v(12), m.v(4)), s.Gap(m.v(6))).Children(func() {
		ui.Text(func() string {
			if strings.TrimSpace(l.query.Get()) != "" || l.clipFilter.Get() != "" {
				return "No matching entries."
			}
			return "No clipboard history yet."
		}).Style(s.FontSize(m.v(13)), s.TextColor(colors.textSecondary))
		ui.Text("Text, links, colors and copied files are saved here.").Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
	})
}

func (l *launcher) clipRow(item clipItem) {
	m := l.metrics
	row := ui.Row().Style(
		s.Height(m.v(42)), s.Padding(0, m.v(8)), s.Radius(m.v(9)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(9)),
		s.Hover(s.Background(colors.controlFill)),
		s.When(func() bool { return l.clipChosen.Get() == item.ID }, s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer),
	).OnClick(func() {
		l.clipChosen.Set(item.ID)
		l.input.Focus()
	}).Children(func() {
		l.clipIcon(item)
		ui.Column().Style(s.Grow(1), s.Gap(m.v(1))).Children(func() {
			ui.Text(clipPreview(item)).Style(s.SingleLine(true), s.FontSize(m.v(13)), s.TextColor(colors.textPrimary))
			ui.Text(clipTypeLabel(item)).Style(s.SingleLine(true), s.FontSize(m.v(10.5)), s.TextColor(colors.textTertiary))
		})
	})
	l.clipEls[item.ID] = row
}

func (l *launcher) clipIcon(item clipItem) {
	m := l.metrics
	if item.Kind == clipColor {
		col := s.Hex(item.Text)
		ui.Box().Style(
			s.Width(m.v(26)), s.Height(m.v(26)), s.NoShrink(true), s.Radius(m.v(7)),
			s.Background(col), s.BorderWidth(1), s.BorderColor(colors.tileBorder),
		)
		return
	}
	if item.Kind == clipImage {
		if bmp := l.clipBitmap(item, 26); bmp != nil {
			ui.Image(bmp).Fit(ui.Cover).Style(
				s.Width(m.v(26)), s.Height(m.v(26)), s.NoShrink(true), s.Radius(m.v(7)),
			)
			return
		}
		l.iconTile(glyphCamera, tintPurple, m.v(26))
		return
	}
	switch item.Kind {
	case clipLink:
		l.iconTile(glyphGlobe, tintSky, m.v(26))
	case clipFiles:
		l.iconTile(glyphFolder, tintBlue, m.v(26))
	default:
		l.iconTile(glyphClipboard, tintGray, m.v(26))
	}
}

func (l *launcher) clipPreviewCard(item clipItem) {
	m := l.metrics
	ui.Box().Style(
		s.Width(s.Fill), s.Height(m.v(160)),
		s.Padding(m.v(14)), s.Radius(m.v(12)),
		s.Background(colors.controlFill),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
	).Children(func() {
		switch item.Kind {
		case clipImage:
			if bmp := l.clipBitmap(item, 420); bmp != nil {
				ui.Image(bmp).Fit(ui.Contain).Style(
					s.Width(s.Fill), s.Height(m.v(132)), s.Radius(m.v(8)),
				)
			} else {
				ui.Text("Image unavailable").Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary))
			}
		case clipColor:
			ui.Row().Style(s.Gap(m.v(12)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(
					s.Width(m.v(96)), s.Height(m.v(96)), s.Radius(m.v(12)),
					s.Background(s.Hex(item.Text)), s.BorderWidth(1), s.BorderColor(colors.tileBorder),
				)
				ui.Column().Style(s.Gap(m.v(3))).Children(func() {
					ui.Text(item.Text).Style(s.FontSize(m.v(15)), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
					ui.Text("Color").Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
				})
			})
		case clipLink:
			ui.Column().Style(s.Gap(m.v(8))).Children(func() {
				ui.Row().Style(s.Gap(m.v(7)), s.Align(s.Center)).Children(func() {
					ui.Icon(glyphGlobe).Style(s.Width(m.v(16)), s.Height(m.v(16)), s.TextColor(colors.textSecondary))
					ui.Text("Link").Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
				})
				ui.Text(item.Text).Style(s.FontSize(m.v(13.5)), s.LineHeight(1.4), s.TextColor(colors.textPrimary), s.MaxLines(4))
			})
		case clipFiles:
			ui.Column().Style(s.Gap(m.v(5))).Children(func() {
				for i, path := range item.Files {
					if i >= 4 {
						ui.Text(fmt.Sprintf("+%d more files", len(item.Files)-4)).Style(s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
						break
					}
					ui.Text(filepath.Base(path)).Style(s.SingleLine(true), s.FontSize(m.v(13)), s.TextColor(colors.textPrimary))
				}
			})
		default:
			ui.Text(item.Text).Style(s.FontSize(m.v(13)), s.LineHeight(1.45), s.TextColor(colors.textPrimary), s.MaxLines(6))
		}
	})
}

func (l *launcher) clipInfo(item clipItem) {
	m := l.metrics
	ui.Column().Style(s.Gap(m.v(2)), s.Padding(m.v(8), 0, 0, 0)).Children(func() {
		ui.Text("Information").Style(s.FontSize(m.v(11.5)), s.FontWeight(s.Medium), s.TextColor(colors.textTertiary))
		l.clipInfoRow("Type", clipTypeLabel(item))
		l.clipInfoRow("Source", "Clipboard")
		l.clipInfoRow("Size", clipSizeLabel(item))
		if item.Kind == clipImage {
			l.clipInfoRow("Dimensions", fmt.Sprintf("%d × %d", item.ImageW, item.ImageH))
		}
		l.clipInfoRow("Copied", clipCopiedLabel(item.CopiedAt))
	})
}

func (l *launcher) clipInfoRow(label, value string) {
	m := l.metrics
	ui.Row().Style(s.Height(m.v(22)), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(m.v(12)), s.TextColor(colors.textTertiary), s.Width(m.v(70)))
		ui.Text(value).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12)), s.TextColor(colors.textSecondary), s.TextAlign(s.End))
	})
}
