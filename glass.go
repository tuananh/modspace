package main

import (
	"strings"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type glassLevel int

const (
	glassOff glassLevel = iota
	glassSubtle
	glassRegular
	glassStrong
)

var glassLevels = []struct {
	id    string
	label string
}{
	{"off", "Off"},
	{"subtle", "Subtle"},
	{"regular", "Regular"},
	{"strong", "Strong"},
}

func parseGlassLevel(value string) glassLevel {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "off":
		return glassOff
	case "subtle":
		return glassSubtle
	case "strong":
		return glassStrong
	default:
		return glassRegular
	}
}

func glassLevelID(level glassLevel) string {
	for _, item := range glassLevels {
		if parseGlassLevel(item.id) == level {
			return item.id
		}
	}
	return "regular"
}

func glassLevelLabel(level glassLevel) string {
	for _, item := range glassLevels {
		if parseGlassLevel(item.id) == level {
			return item.label
		}
	}
	return "Regular"
}

// glassMaterial returns the material for the selected level. It is off,
// so the element keeps its ordinary background, when the setting is Off.
func (l *launcher) glassMaterial(interactive bool) (glass.Glass, bool) {
	level := parseGlassLevel(l.cfg.Glass)
	if level == glassOff {
		return glass.Glass{}, false
	}
	tint := colors.glass
	alpha := float32(tint.A) / 255
	clarity := float32(0.25)
	switch level {
	case glassSubtle:
		alpha *= 0.65
		clarity = 0.7
	case glassStrong:
		alpha = min(alpha*1.3, 1)
		clarity = 0
	}
	return glass.Glass{
		Style:       glass.Regular,
		Tint:        s.RGBA(tint.R, tint.G, tint.B, alpha),
		Interactive: interactive,
		Clarity:     clarity,
	}, true
}

func (l *launcher) glassify(el ui.Element, interactive bool) ui.Element {
	if material, ok := l.glassMaterial(interactive); ok {
		return el.Material(material)
	}
	return el
}

// panelGlassMaterial is the glass over the panel's own gradient. It keeps
// the tint lighter than a small control's so the full surface does not
// become opaque; the glass rim and its bend still read.
func (l *launcher) panelGlassMaterial() (glass.Glass, bool) {
	material, ok := l.glassMaterial(false)
	if !ok {
		return glass.Glass{}, false
	}
	tint := material.Tint
	material.Tint = s.RGBA(tint.R, tint.G, tint.B, float32(tint.A)/255*0.45)
	return material, true
}
