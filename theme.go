package main

import (
	"math"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// metrics scales the design tokens of the palette, which are written for a
// 750×475 panel and enlarged on wide displays so the launcher keeps its
// proportions. Every length in the interface comes through it; the tokens
// are rounded once, here, so two elements that should line up never differ
// by a fraction of a pixel.
type metrics struct {
	scale float32
}

// newMetrics derives the interface scale from the display the palette will
// open on. A config value overrides it.
func newMetrics(d mygo.Display, override float64) metrics {
	// The design is 750×475 DIPs at 100%; it does not grow with the display.
	// A user who wants a larger palette sets "scale" in the config.
	scale := 1.0
	if override > 0 {
		scale = override
	}
	return metrics{scale: float32(scale)}
}

func (m metrics) v(x float32) float32 {
	return float32(math.Round(float64(x * m.scale)))
}

var (
	// The base design is a 750×475 palette on a 26-point continuous corner.
	panelWidth  float32 = 750
	panelHeight float32 = 475
)

// paletteMetrics are the lengths the palette uses, scaled.
type paletteMetrics struct {
	scale float32

	panelW, panelH float32
	radius         float32

	headerHeight float32
	headerTop    float32
	headerPadX   float32
	searchIcon   float32
	searchFont   float32
	headerGap    float32

	listPadX    float32
	rowHeight   float32
	rowIcon     float32
	rowPadX     float32
	rowPadY     float32
	rowGap      float32
	rowRadius   float32
	titleFont   float32
	kindFont    float32
	sectionFont float32
	sectionTop  float32
	sectionGap  float32

	footerHeight float32
	footerInset  float32
	barButton    float32
	barRadius    float32
	footerFont   float32
	keyCapH      float32
	keyCapFont   float32

	menuWidth  float32
	menuRow    float32
	menuFont   float32
	menuPad    float32
	menuRadius float32

	toastFont float32

	iconRadiusRatio float32
}

// v rounds a base length at this surface's scale.
func (m paletteMetrics) v(x float32) float32 {
	return float32(math.Round(float64(x * m.scale)))
}

func newPaletteMetrics(m metrics) paletteMetrics {
	return paletteMetrics{
		scale:           m.scale,
		panelW:          m.v(panelWidth),
		panelH:          m.v(panelHeight),
		radius:          m.v(26),
		headerHeight:    m.v(42),
		headerTop:       m.v(7),
		headerPadX:      m.v(16),
		searchIcon:      m.v(19),
		searchFont:      m.v(20),
		headerGap:       m.v(12),
		listPadX:        m.v(10),
		rowHeight:       m.v(38),
		rowIcon:         m.v(26),
		rowPadX:         m.v(8),
		rowPadY:         m.v(6),
		rowGap:          m.v(10),
		rowRadius:       m.v(10),
		titleFont:       m.v(13.5),
		kindFont:        m.v(12),
		sectionFont:     m.v(11.5),
		sectionTop:      m.v(16),
		sectionGap:      m.v(4),
		footerHeight:    m.v(38),
		footerInset:     m.v(10),
		barButton:       m.v(38),
		barRadius:       m.v(19),
		footerFont:      m.v(12.5),
		keyCapH:         m.v(18),
		keyCapFont:      m.v(10.5),
		menuWidth:       m.v(252),
		menuRow:         m.v(32),
		menuFont:        m.v(13),
		menuPad:         m.v(6),
		menuRadius:      m.v(16),
		toastFont:       m.v(13),
		iconRadiusRatio: 0.235,
	}
}

// colors is the alpha ramp: white ink at fixed stops over the dark surface. Depth comes from the surface's own gradient; no gray chrome.
var colors = struct {
	selection     s.Color
	rowHover      s.Color
	menuHover     s.Color
	controlFill   s.Color
	border        s.Color
	borderSoft    s.Color
	textPrimary   s.Color
	textSecondary s.Color
	textTertiary  s.Color
	iconMuted     s.Color
	white         s.Color
	black         s.Color
}{
	selection:     s.RGBA(255, 255, 255, 0.10),
	rowHover:      s.RGBA(255, 255, 255, 0.055),
	menuHover:     s.RGBA(255, 255, 255, 0.10),
	controlFill:   s.RGBA(255, 255, 255, 0.10),
	border:        s.RGBA(255, 255, 255, 0.18),
	borderSoft:    s.RGBA(255, 255, 255, 0.10),
	textPrimary:   s.RGBA(255, 255, 255, 1),
	textSecondary: s.RGBA(255, 255, 255, 0.60),
	textTertiary:  s.RGBA(255, 255, 255, 0.40),
	iconMuted:     s.RGBA(255, 255, 255, 0.55),
	white:         s.RGBA(255, 255, 255, 1),
	black:         s.RGBA(0, 0, 0, 1),
}

// look holds the shared style bundles, made once as the window opens.
type look struct {
	m paletteMetrics

	root   s.Attr
	panel  s.Attr
	header s.Attr
	input  s.Attr
	search s.Attr

	list    s.Attr
	row     s.Attr
	rowSel  s.Attr
	rowHov  s.Attr
	title   s.Attr
	kind    s.Attr
	section s.Attr

	footer      s.Attr
	barButton   s.Attr
	barHover    s.Attr
	barText     s.Attr
	actionGroup s.Attr

	menuPanel s.Attr
	menuRow   s.Attr
	menuHover s.Attr
	menuText  s.Attr
	menuKey   s.Attr

	keyCap s.Attr
	toast  s.Attr
}

func newLook(m paletteMetrics) *look {
	l := &look{m: m}
	l.root = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Font("Inter"), s.FontSize(m.titleFont),
		s.TextColor(colors.textPrimary),
	)
	l.panel = s.Of(
		s.Position(s.Absolute), s.Top(0), s.Left(0),
		s.Width(m.panelW), s.Height(m.panelH),
		s.Radius(m.radius),
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: s.Hex("#26262c"), To: s.Hex("#141417")}),
		s.BorderWidth(m.v(1)),
		s.BorderColor(s.RGBA(255, 255, 255, 0.12)),
		s.Overflow(s.Clip),
	)
	l.header = s.Of(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0),
		s.Height(m.headerHeight+m.headerTop),
		s.Padding(m.headerTop, m.headerPadX, 0, m.headerPadX),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.headerGap),
	)
	l.search = s.Of(s.Width(m.searchIcon), s.Height(m.searchIcon), s.TextColor(colors.iconMuted), s.NoShrink(true))
	l.input = s.Of(
		s.Grow(1), s.Height(m.headerHeight),
		s.FontSize(m.searchFont), s.TextColor(colors.textPrimary),
		s.Background(s.Transparent), s.BorderWidth(0),
		s.Padding(0),
		s.Focused(s.BorderWidth(0), s.Background(s.Transparent)),
	)
	l.list = s.Of(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		s.Background(s.Transparent),
	)
	l.row = s.Of(
		s.Height(m.rowHeight), s.Width(s.Fill),
		s.Padding(m.rowPadY, m.rowPadX),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.rowGap),
		s.Radius(m.rowRadius), s.NoShrink(true),
		s.Margin(0, 0, m.v(1), 0),
		s.Cursor(s.CursorPointer),
	)
	l.rowSel = s.Background(colors.selection)
	l.rowHov = s.Background(colors.rowHover)
	l.title = s.Of(s.Grow(1), s.SingleLine(true), s.FontSize(m.titleFont), s.TextColor(colors.textPrimary))
	l.kind = s.Of(s.FontSize(m.kindFont), s.TextColor(colors.textTertiary), s.SingleLine(true), s.NoShrink(true))
	l.section = s.Of(
		s.FontSize(m.sectionFont), s.FontWeight(s.Medium),
		s.TextColor(colors.textSecondary),
		s.Padding(m.sectionTop, m.v(6), m.sectionGap, m.v(6)),
		s.NoShrink(true),
	)

	l.footer = s.Of(
		s.Position(s.Absolute), s.Left(m.footerInset), s.Right(m.footerInset),
		s.Bottom(m.footerInset), s.Height(m.barButton),
		s.Direction(s.Horizontal), s.Align(s.Center),
	)
	l.barButton = s.Of(
		s.Height(m.barButton), s.Radius(m.barRadius),
		s.Padding(0, m.v(10)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Gap(m.v(6)),
		s.Cursor(s.CursorPointer),
	)
	l.barHover = s.Background(colors.rowHover)
	l.barText = s.Of(s.FontSize(m.footerFont), s.FontWeight(s.Medium), s.TextColor(colors.textPrimary))
	l.actionGroup = s.Of(
		s.Height(m.barButton), s.Radius(m.barRadius), s.Padding(m.v(3)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(2)),
		s.Shadow(s.BoxShadow{Y: m.v(2), Blur: m.v(10), Color: s.RGBA(0, 0, 0, 0.25)}),
	)

	l.menuPanel = s.Of(
		s.Position(s.Absolute), s.Width(m.menuWidth),
		s.Background(s.RGBA(30, 30, 34, 0.97)),
		s.Padding(m.menuPad), s.Radius(m.menuRadius),
		s.Shadow(
			s.BoxShadow{Y: m.v(12), Blur: m.v(36), Color: s.RGBA(0, 0, 0, 0.5)},
			s.BoxShadow{Y: m.v(1), Blur: m.v(4), Color: s.RGBA(0, 0, 0, 0.3)},
		),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.borderSoft),
	)
	l.menuRow = s.Of(
		s.Height(m.menuRow), s.Width(s.Fill),
		s.Padding(0, m.v(8)), s.Radius(m.v(9)),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(m.v(9)),
		s.Cursor(s.CursorPointer),
	)
	l.menuHover = s.Background(colors.menuHover)
	l.menuText = s.Of(s.FontSize(m.menuFont), s.TextColor(colors.textPrimary), s.Grow(1), s.SingleLine(true))
	l.menuKey = s.Of(s.FontSize(m.v(11)), s.TextColor(colors.textTertiary), s.SingleLine(true))

	l.keyCap = s.Of(
		s.Height(m.keyCapH), s.MinWidth(m.keyCapH),
		s.Padding(0, m.v(4)),
		s.Radius(m.v(5)),
		s.BorderWidth(m.v(1)), s.BorderColor(colors.border),
		s.Align(s.Center), s.Justify(s.Center),
		s.FontSize(m.keyCapFont), s.TextColor(colors.textSecondary),
	)
	l.toast = s.Of(
		s.Position(s.Absolute), s.Left(s.Fill), s.Right(s.Fill),
		s.Bottom(m.footerHeight+m.footerInset+m.v(14)),
		s.Align(s.Center),
	)
	return l
}

// fadeMask dissolves the list into the panel where it passes under the
// floating header and footer, as the scroll-driven edge dissolve does. The bands are measured from the window's edges.
func fadeMask(m paletteMetrics) ui.Mask {
	bottom := m.footerHeight + m.footerInset + m.v(6)
	top := m.headerTop + m.headerHeight
	h := m.panelH
	black := s.RGB(0, 0, 0)
	return ui.Mask{Image: ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
		{Color: s.Transparent, At: 0},
		{Color: black, At: top / h},
		{Color: black, At: 1 - bottom/h},
		{Color: s.Transparent, At: 1},
	}}}
}
