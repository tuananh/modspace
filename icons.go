package main

import (
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tint is the ground of an icon tile: the feature's color, a lighter shade
// at its top and a deeper one below.
type tint struct {
	top    s.Color
	bottom s.Color
}

var (
	tintGreen  = tint{s.Hex("#58E08B"), s.Hex("#1E9E5A")}
	tintBlue   = tint{s.Hex("#5AA7FF"), s.Hex("#2166E8")}
	tintTeal   = tint{s.Hex("#3EE0D0"), s.Hex("#0E9388")}
	tintOrange = tint{s.Hex("#FFB340"), s.Hex("#E07800")}
	tintIndigo = tint{s.Hex("#8C8CFF"), s.Hex("#4F46E5")}
	tintPurple = tint{s.Hex("#C07CFF"), s.Hex("#7A2BE2")}
	tintGray   = tint{s.Hex("#A6A6B2"), s.Hex("#5A5A66")}
	tintSlate  = tint{s.Hex("#94A3B8"), s.Hex("#475569")}
	tintSky    = tint{s.Hex("#66C7FF"), s.Hex("#0B84D8")}
	tintRed    = tint{s.Hex("#FF7A7A"), s.Hex("#D32F2F")}
)

// glyph parses one of the small line icons the interface uses, drawn on
// the current text color and at the size its style gives.
func glyph(body string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`))
}

var (
	glyphSearch      = glyph(`<circle cx="11" cy="11" r="7"/><path d="m20 20-3.6-3.6"/>`)
	glyphMenu        = glyph(`<path d="M4 9h16"/><path d="M4 15h16"/>`)
	glyphTerminal    = glyph(`<path d="m4 7 4 5-4 5"/><path d="M12 17h8"/>`)
	glyphFolder      = glyph(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	glyphGear        = glyph(`<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1.11-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1.11 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34H9a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87V9a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.55 1z"/>`)
	glyphLock        = glyph(`<rect x="4" y="10.5" width="16" height="10" rx="2.2"/><path d="M8 10.5V7a4 4 0 0 1 8 0v3.5"/>`)
	glyphMoon        = glyph(`<path d="M20.8 13.2A8.6 8.6 0 1 1 10.8 3.2a6.8 6.8 0 0 0 10 10z"/>`)
	glyphCamera      = glyph(`<rect x="3" y="7" width="18" height="13" rx="2.4"/><circle cx="12" cy="13.4" r="3.6"/><path d="m8 7 1.6-2.4h4.8L16 7"/>`)
	glyphSliders     = glyph(`<path d="M4 7h9"/><path d="M17 7h3"/><circle cx="15" cy="7" r="2"/><path d="M4 17h3"/><path d="M11 17h9"/><circle cx="9" cy="17" r="2"/>`)
	glyphRefresh     = glyph(`<path d="M20 11a8 8 0 1 0-2.4 6.3"/><path d="M20 4v7h-7"/>`)
	glyphInfo        = glyph(`<circle cx="12" cy="12" r="8.5"/><path d="M12 11v5"/><circle cx="12" cy="8" r=".6" fill="currentColor" stroke="none"/>`)
	glyphPower       = glyph(`<path d="M12 3v9"/><path d="M6.3 6.3a8 8 0 1 0 11.4 0"/>`)
	glyphVolume      = glyph(`<path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>`)
	glyphVolumeUp    = glyph(`<path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>`)
	glyphVolumeDown  = glyph(`<path d="M11 5 6 9H2v6h4l5 4z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/>`)
	glyphVolumeMute  = glyph(`<path d="M11 5 6 9H2v6h4l5 4z"/><path d="m16 9 5 5"/><path d="m21 9-5 5"/>`)
	glyphGlobe       = glyph(`<circle cx="12" cy="12" r="8.5"/><path d="M3.5 12h17"/><path d="M12 3.5a13 13 0 0 1 0 17a13 13 0 0 1 0-17z"/>`)
	glyphCopy        = glyph(`<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V6a2 2 0 0 1 2-2h9"/>`)
	glyphStar        = glyph(`<path d="m12 3.5 2.7 5.5 6 .9-4.3 4.2 1 6-5.4-2.8-5.4 2.8 1-6L3.3 9.9l6-.9z"/>`)
	glyphCheck       = glyph(`<path d="m5 12.5 4.5 4.5L19 7.5"/>`)
	glyphReveal      = glyph(`<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><path d="M12 11v5"/><path d="m9.5 13.5 2.5 2.5 2.5-2.5"/>`)
	glyphLogin       = glyph(`<path d="M14 4h4a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-4"/><path d="M10 16l4-4-4-4"/><path d="M14 12H3"/>`)
	glyphEnter       = glyph(`<path d="M9 10 4 15l5 5"/><path d="M20 4v7a4 4 0 0 1-4 4H4"/>`)
	glyphArrowRight  = glyph(`<path d="M5 12h14"/><path d="m13 6 6 6-6 6"/>`)
	glyphArrowLeft   = glyph(`<path d="M19 12H5"/><path d="m11 6-6 6 6 6"/>`)
	glyphLogout      = glyph(`<path d="M14 4h4a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2h-4"/><path d="M10 8l-4 4 4 4"/><path d="M3 12h11"/>`)
	glyphChevronUp   = glyph(`<path d="m6 14 6-6 6 6"/>`)
	glyphChevronDown = glyph(`<path d="m6 10 6 6 6-6"/>`)
	glyphClose       = glyph(`<path d="M6 6l12 12"/><path d="M18 6 6 18"/>`)
	glyphKeyboard    = glyph(`<rect x="2.5" y="6" width="19" height="12" rx="2.2"/><path d="M6.5 10h.01M10.5 10h.01M14.5 10h.01M18 10h.01M7 14h10"/>`)
	glyphSmile       = glyph(`<circle cx="12" cy="12" r="8.5"/><path d="M8.5 14.5s1.4 2 3.5 2 3.5-2 3.5-2"/><path d="M9 9.5h.01M15 9.5h.01"/>`)
	glyphClipboard   = glyph(`<rect x="5" y="4" width="14" height="17" rx="2.2"/><path d="M9 4V3h6v1"/><path d="M9 9h6M9 13h6M9 17h4"/>`)
	glyphCalculator  = glyph(`<rect x="4.5" y="2.5" width="15" height="19" rx="2.5"/><path d="M8 7h8"/><path d="M8 11h.01M12 11h.01M16 11h.01M8 15h.01M12 15h.01M16 15h.01M8 18h4"/>`)
	glyphList        = glyph(`<path d="M8 6h12M8 12h12M8 18h12"/><path d="M4 6h.01M4 12h.01M4 18h.01"/>`)
	glyphGrid        = glyph(`<rect x="3.2" y="3.2" width="17.6" height="17.6" rx="3.2"/><rect x="6.9" y="6.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="10.9" y="6.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="14.9" y="6.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="6.9" y="10.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="10.9" y="10.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="14.9" y="10.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="6.9" y="14.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="10.9" y="14.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/><rect x="14.9" y="14.9" width="2.2" height="2.2" rx=".6" fill="currentColor" stroke="none"/>`)
	glyphPin         = glyph(`<path d="M9 4h6l-1 6 4 4H6l4-4z"/><path d="M12 14v6"/>`)
	glyphSpark       = glyph(`<path d="M12 3l1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8z"/><path d="M19 16l.8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8z"/>`)
	glyphFlask       = glyph(`<path d="M9 3h6"/><path d="M10 3v6l-5.6 9.3A2 2 0 0 0 6.1 21h11.8a2 2 0 0 0 1.7-2.7L14 9V3"/><path d="M7.2 15h9.6"/><path d="M8.6 18h6.8"/>`)
	glyphSun         = glyph(`<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41"/>`)
)

// iconTile draws a white glyph on its tint's gradient, the shape of an app
// icon: a rounded tile with a continuous corner and a top edge light.
func (l *launcher) iconTile(g *ui.SVG, t tint, size float32) ui.Element {
	glyphSize := size * 0.56
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Radius(size*l.metrics.iconRadiusRatio),
		ui.GradientFill(ui.LinearGradient{From: t.top, To: t.bottom, Angle: 180}),
		s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1), s.BorderColor(colors.tileBorder),
	).Children(func() {
		ui.Icon(g).Style(s.Width(glyphSize), s.Height(glyphSize), s.TextColor(colors.white))
	})
}

// appIcon draws an application's icon in the row's slot, or a letter tile
// while the theme has no icon for it.
func (l *launcher) bitmapIcon(icon *ui.Bitmap, size float32) ui.Element {
	if icon == nil {
		return l.iconTile(glyphGear, tintSlate, size)
	}
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Radius(size*l.metrics.iconRadiusRatio), s.Overflow(s.Clip),
	).Children(func() {
		ui.Image(icon).Style(s.Width(size), s.Height(size))
	})
}

func (l *launcher) appIcon(e entry) ui.Element {
	size := l.metrics.rowIcon
	if e.icon != nil {
		return l.bitmapIcon(e.icon, size)
	}
	letter := "?"
	for _, r := range e.name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			letter = strings.ToUpper(string(r))
			break
		}
	}
	return ui.Box().Style(
		s.Width(size), s.Height(size), s.NoShrink(true),
		s.Radius(size*l.metrics.iconRadiusRatio),
		ui.GradientFill(ui.LinearGradient{From: tintSlate.top, To: tintSlate.bottom, Angle: 180}),
		s.Align(s.Center), s.Justify(s.Center),
		s.BorderWidth(1), s.BorderColor(colors.tileBorder),
	).Children(func() {
		ui.Text(letter).Style(s.FontSize(size*0.42), s.FontWeight(s.Semibold), s.TextColor(colors.white))
	})
}

// entryIcon is a row's leading slot, always the same size whatever fills it.
func (l *launcher) entryIcon(e entry) ui.Element {
	switch {
	case e.icon != nil:
		return l.appIcon(e)
	case e.kind == kindApp:
		return l.appIcon(e)
	case e.glyph != nil:
		return l.iconTile(e.glyph, e.tint, l.metrics.rowIcon)
	default:
		return l.iconTile(glyphTerminal, tintGray, l.metrics.rowIcon)
	}
}
