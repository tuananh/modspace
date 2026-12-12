package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// openEmoji opens the picker with an empty query.
func (l *launcher) openEmoji() {
	l.emojiOpen.Set(true)
	l.emojiHover.Set("")
	l.emojiCategory.Set("all")
	l.query.Set("")
	l.landEmoji()
	l.scroll.ScrollTo(0, 0)
	l.input.Focus()
}

// openEmojiQuery opens the picker from a ":" prefix, preserving the text
// after the colon as the filter.
func (l *launcher) openEmojiQuery(q string) {
	l.emojiOpen.Set(true)
	l.emojiHover.Set("")
	l.emojiCategory.Set("all")
	l.query.Set(q)
	l.landEmoji()
	l.scroll.ScrollTo(0, 0)
	l.input.Focus()
}

func (l *launcher) closeEmoji() {
	l.emojiOpen.Set(false)
	l.emojiHover.Set("")
	l.query.Set("")
	l.emojiCategory.Set("all")
	l.land()
	l.input.Focus()
}

func (l *launcher) emojiResults() emojiResults {
	if l.emojiMemo == nil {
		return searchEmojiRecents(l.query.Peek(), l.emojiCategory.Peek(), l.cfg.PinnedEmoji, l.cfg.RecentEmoji)
	}
	return l.emojiMemo.Get()
}

func (l *launcher) emojiFlat() []emojiItem {
	res := l.emojiResults()
	out := make([]emojiItem, 0, len(res.recent)+len(res.pinned)+len(res.rest))
	out = append(out, res.recent...)
	out = append(out, res.pinned...)
	out = append(out, res.rest...)
	return out
}

func (l *launcher) chosenEmoji() (emojiItem, bool) {
	if !l.emojiOpen.Peek() {
		return emojiItem{}, false
	}
	if char := l.emojiChosen.Peek(); char != "" {
		if item, ok := emojiFor(char); ok {
			return item, true
		}
	}
	flat := l.emojiFlat()
	if len(flat) == 0 {
		return emojiItem{}, false
	}
	return flat[0], true
}

// landEmoji keeps the keyboard selection in the visible grid.
func (l *launcher) landEmoji() {
	if !l.emojiOpen.Peek() {
		return
	}
	flat := l.emojiFlat()
	if len(flat) == 0 {
		l.emojiChosen.Set("")
		return
	}
	char := l.emojiChosen.Peek()
	found := false
	for _, item := range flat {
		if item.Char == char {
			found = true
			break
		}
	}
	if !found {
		l.emojiChosen.Set(flat[0].Char)
	}
}

func (l *launcher) moveEmoji(dx, dy int) {
	flat := l.emojiFlat()
	if len(flat) == 0 {
		return
	}
	idx := 0
	chosen := l.emojiChosen.Peek()
	for i, item := range flat {
		if item.Char == chosen {
			idx = i
			break
		}
	}
	if dx != 0 {
		idx = max(0, min(idx+dx, len(flat)-1))
	} else {
		cols, _ := l.emojiGrid()
		res := l.emojiResults()
		sections := [][]emojiItem{res.recent, res.pinned, res.rest}
		section, local := 0, 0
		offset := 0
		for i, items := range sections {
			if idx < offset+len(items) {
				section, local = i, idx-offset
				break
			}
			offset += len(items)
		}
		target := local + dy*cols
		if target >= 0 && target < len(sections[section]) {
			idx = offset + target
		} else if dy > 0 {
			idx = len(flat) - 1
			next := offset + len(sections[section])
			for i := section + 1; i < len(sections); i++ {
				if len(sections[i]) > 0 {
					idx = next + min(local%cols, len(sections[i])-1)
					break
				}
				next += len(sections[i])
			}
		} else {
			idx = 0
			prev := offset
			for i := section - 1; i >= 0; i-- {
				prev -= len(sections[i])
				if len(sections[i]) > 0 {
					lastStart := ((len(sections[i]) - 1) / cols) * cols
					idx = prev + lastStart + min(local%cols, len(sections[i])-1-lastStart)
					break
				}
			}
		}
	}
	idx = max(0, min(idx, len(flat)-1))
	item := flat[idx]
	l.emojiChosen.Set(item.Char)
	if el, ok := l.emojiEls[item.Char]; ok {
		el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
	}
}

func (l *launcher) copyChosenEmoji() {
	item, ok := l.chosenEmoji()
	if !ok {
		return
	}
	mygo.Clipboard.WriteText(item.display(l.emojiTone.Peek()))
	l.recordEmojiUse(item.Char)
	l.hide()
}

func (l *launcher) emojiPinnedSet() map[string]bool {
	out := make(map[string]bool, len(l.cfg.PinnedEmoji))
	for _, char := range l.cfg.PinnedEmoji {
		out[char] = true
	}
	return out
}

func (l *launcher) recordEmojiUse(char string) {
	l.cfg.RecentEmoji = addRecentEmoji(l.cfg.RecentEmoji, char)
	_ = l.cfg.save()
	l.emojiRecentsRev.Update(func(n int) int { return n + 1 })
}

func (l *launcher) toggleEmojiPin() {
	item, ok := l.chosenEmoji()
	if !ok {
		return
	}
	pins := l.cfg.PinnedEmoji
	next := make([]string, 0, len(pins)+1)
	found := false
	for _, char := range pins {
		if char == item.Char {
			found = true
			continue
		}
		next = append(next, char)
	}
	if !found {
		next = append([]string{item.Char}, next...)
		l.showToast("Pinned "+item.Char, toastSuccess)
	} else {
		l.showToast("Unpinned "+item.Char, toastPlain)
	}
	l.cfg.PinnedEmoji = next
	_ = l.cfg.save()
	l.emojiPinsRev.Update(func(n int) int { return n + 1 })
}

func (l *launcher) emojiActionMenu() []menuItem {
	item, ok := l.chosenEmoji()
	if !ok {
		return nil
	}
	pinned := l.emojiPinnedSet()[item.Char]
	pinLabel := "Pin Emoji"
	if pinned {
		pinLabel = "Unpin Emoji"
	}
	return []menuItem{
		{label: "Copy Emoji", shortcut: "↵", glyph: glyphCopy, run: l.copyChosenEmoji},
		{label: pinLabel, shortcut: "Ctrl+Shift+F", glyph: glyphPin, run: l.toggleEmojiPin},
		{label: "Copy Name", glyph: glyphCopy, run: func() {
			mygo.Clipboard.WriteText(item.Name)
			l.showToast("Name copied", toastPlain)
		}},
	}
}

// emojiToneSelect is the skin-tone dropdown beside the category dropdown.
func (l *launcher) emojiToneSelect() {
	m := l.metrics
	sel := ui.SelectBase(l.emojiTone)
	sel.Trigger.Label("Skin tone").Style(
		s.Width(m.v(180)), s.Height(m.v(26)),
		s.Padding(0, m.v(9)), s.Radius(m.v(13)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(5)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Text(func() string { return emojiToneSwatch(l.emojiTone.Get()) }).
			Style(s.FontSize(m.v(15)), s.NoShrink(true))
		ui.Text(func() string { return emojiToneTitle(l.emojiTone.Get()) }).
			Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, tone := range emojiTones {
			item := sel.Item(tone.id).Label(tone.label).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(emojiToneSwatch(tone.id)).Style(s.FontSize(m.v(15)), s.NoShrink(true))
				ui.Text(tone.label).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if normalizeEmojiTone(l.emojiTone.Peek()) == tone.id {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
}

// emojiCategorySelect is the category dropdown beside the search field.
func (l *launcher) emojiCategorySelect() {
	m := l.metrics
	sel := ui.SelectBase(l.emojiCategory)
	sel.Trigger.Label("Emoji category").Style(
		s.Width(m.v(142)), s.Height(m.v(26)),
		s.Padding(0, m.v(9)), s.Radius(m.v(13)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(5)),
		s.Background(colors.controlFill),
		s.Hover(s.Background(colors.controlHover)),
		s.Cursor(s.CursorPointer), s.NoShrink(true),
	).Children(func() {
		ui.Icon(glyphGrid).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.NoShrink(true), s.TextColor(colors.textTertiary))
		ui.Text(func() string { return emojiCategoryLabel(l.emojiCategory.Get()) }).
			Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12)), s.FontWeight(s.Medium), s.TextColor(colors.textSecondary))
		ui.Icon(glyphChevronDown).Style(s.Width(m.v(13)), s.Height(m.v(13)), s.TextColor(colors.textTertiary))
	})
	sel.Popup(func(panel ui.Element) {
		panel.Style(
			s.Background(colors.menu), s.Padding(m.v(6)), s.Radius(m.v(12)),
			s.BorderWidth(m.v(1)), s.BorderColor(colors.menuBorder),
			s.Shadow(s.BoxShadow{Y: m.v(8), Blur: m.v(24), Color: colors.shadow}),
		)
		for _, cat := range emojiCategories {
			item := sel.Item(cat.id).Label(cat.label).Style(
				s.Height(m.v(30)), s.Width(s.Fill), s.Padding(0, m.v(8)), s.Radius(m.v(7)),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(8)),
				s.Hover(s.Background(colors.controlFill)),
			)
			item.Children(func() {
				ui.Text(cat.label).Style(s.Grow(1), s.SingleLine(true), s.FontSize(m.v(12.5)), s.TextColor(colors.textPrimary))
				if l.emojiCategory.Peek() == cat.id {
					ui.Icon(glyphCheck).Style(s.Width(m.v(14)), s.Height(m.v(14)), s.TextColor(colors.success))
				}
			})
		}
	})
}

// emojiHoverPill shows the hovered emoji's name without taking grid space.
func (l *launcher) emojiFooterName(m paletteMetrics) {
	ui.Dynamic(func() {
		tone := l.emojiTone.Get()
		char := l.emojiHover.Get()
		if char == "" {
			char = l.emojiChosen.Get()
		}
		item, ok := emojiFor(char)
		if !ok {
			return
		}
		name := strings.Title(item.Name)
		pill := ui.Row().Style(
			s.Height(m.barButton), s.Padding(0, m.v(12)), s.Radius(m.barRadius),
			s.Background(colors.controlFill),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(7)),
			s.Cursor(s.CursorDefault), s.NoShrink(true),
		)
		pill = l.glassify(pill, true)
		pill.Label("Emoji: " + name).Children(func() {
			ui.Text(item.display(tone)).Style(s.FontSize(m.v(16)), s.SingleLine(true))
			ui.Text(name).Style(
				s.FontSize(m.v(11.5)), s.TextColor(colors.textSecondary),
				s.SingleLine(true), s.MaxWidth(m.v(280)),
			)
		})
	})
}

// emojiContent draws the pinned row and responsive grid.
func (l *launcher) emojiContent() {
	m := l.metrics
	ui.Dynamic(func() {
		l.query.Get()
		l.emojiCategory.Get()
		l.emojiPinsRev.Get()
		tone := l.emojiTone.Get()
		l.emojiEls = map[string]ui.Element{}
		res := l.emojiResults()
		pinnedSet := l.emojiPinnedSet()
		category := normalizeEmojiCategory(l.emojiCategory.Get())
		filtering := strings.TrimSpace(l.query.Get()) != ""

		ui.Column().Style(s.Width(s.Fill), s.Gap(m.v(4))).Children(func() {
			ui.Spacer().Style(s.Height(m.headerTop + m.headerHeight - m.v(8)))
			cols, cellSize := l.emojiGrid()
			grid := func(items []emojiItem) {
				for start := 0; start < len(items); start += cols {
					end := min(start+cols, len(items))
					ui.Row().Style(
						s.Direction(s.Horizontal), s.Gap(m.v(4)),
					).Children(func() {
						for _, item := range items[start:end] {
							l.emojiCell(item, pinnedSet[item.Char], cellSize, tone)
						}
						for i := end - start; i < cols; i++ {
							ui.Spacer().Style(s.Width(cellSize), s.Height(cellSize))
						}
					})
				}
			}

			if len(res.recent) > 0 {
				ui.Text("Recent").Style(l.look.section)
				grid(res.recent)
			}
			if len(res.pinned) > 0 {
				ui.Text("Pinned").Style(l.look.section)
				grid(res.pinned)
			}
			if len(res.rest) > 0 {
				title := emojiCategoryLabel(category)
				if filtering {
					title = "Results"
				}
				ui.Text(title).Style(l.look.section)
				grid(res.rest)
			}
			if len(res.pinned) == 0 && len(res.rest) == 0 {
				ui.Text("No emoji match.").Style(
					s.Padding(m.v(8), m.v(6)), s.FontSize(m.v(13)), s.TextColor(colors.textTertiary),
				)
			}
			if res.truncated {
				ui.Text(fmt.Sprintf("Showing %d of %d — choose a category to narrow.", len(res.pinned)+len(res.rest), res.total)).
					Style(s.Padding(m.v(8), m.v(6)), s.FontSize(m.v(11.5)), s.TextColor(colors.textTertiary))
			}
			ui.Spacer().Style(s.Height(m.footerHeight + m.footerInset + m.v(30)))
		})
	})
}

// emojiGrid fills the palette width with twelve columns; the glyph inside
// keeps the application icon's size.
func (l *launcher) emojiGrid() (int, float32) {
	m := l.metrics
	gap := m.v(4)
	available := m.panelW - 2*m.listPadX - m.v(7)
	cell := (available - float32(emojiColumns-1)*gap) / float32(emojiColumns)
	return emojiColumns, cell
}

func (l *launcher) emojiCell(item emojiItem, pinned bool, size float32, tone string) {
	m := l.metrics
	cell := ui.Box().Style(
		s.Width(size), s.Height(size), s.Radius(m.v(12)),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Transparent), s.Hover(s.Background(colors.controlFill)),
		s.Cursor(s.CursorPointer),
		s.When(func() bool { return l.emojiChosen.Get() == item.Char },
			s.Background(colors.controlHover),
			s.BorderWidth(m.v(1.5)), s.BorderColor(colors.accent),
		),
		s.When(pinned, s.BorderWidth(m.v(1)), s.BorderColor(colors.accent)),
	).Role(ui.RoleButton).Label(item.Name).
		OnHover(func(in bool) {
			if in {
				l.emojiHover.Set(item.Char)
			} else if l.emojiHover.Peek() == item.Char {
				l.emojiHover.Set("")
			}
		}).
		OnClick(func() {
			l.emojiChosen.Set(item.Char)
			l.copyChosenEmoji()
		}).Children(func() {
		ui.Text(item.display(tone)).Style(s.FontSize(m.rowIcon), s.SingleLine(true))
		if pinned {
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(m.v(6)), s.Right(m.v(6)),
				s.Width(m.v(6)), s.Height(m.v(6)), s.Radius(m.v(3)),
				s.Background(colors.accent),
			)
		}
	})
	l.emojiEls[item.Char] = cell
}
