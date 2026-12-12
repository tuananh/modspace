package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
)

//go:embed themes/*.json
var embeddedThemes embed.FS

// themeColors is the resolved palette used by the whole interface.
type themeColors struct {
	panelTop, panelBottom, panelBorder s.Color

	selection, rowHover, menuHover   s.Color
	controlFill, controlHover        s.Color
	border, borderSoft               s.Color
	textPrimary, textSecondary       s.Color
	textTertiary, iconMuted          s.Color
	loader                           s.Color
	accent, danger, dangerHover      s.Color
	success                          s.Color
	overlay, scrim                   s.Color
	card, cardBorder                 s.Color
	menu, menuBorder                 s.Color
	shadow, tileBorder               s.Color
	glass                            s.Color
	primary, primaryHover, onPrimary s.Color
	white, black                     s.Color
}

// theme is one JSON theme. Its colors are resolved once as it loads.
type theme struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Dark bool   `json:"dark,omitempty"`

	PanelTop    string `json:"panelTop"`
	PanelBottom string `json:"panelBottom"`
	PanelBorder string `json:"panelBorder"`

	Selection    string `json:"selection"`
	RowHover     string `json:"rowHover"`
	MenuHover    string `json:"menuHover"`
	ControlFill  string `json:"controlFill"`
	ControlHover string `json:"controlHover"`
	Border       string `json:"border"`
	BorderSoft   string `json:"borderSoft"`

	TextPrimary   string `json:"textPrimary"`
	TextSecondary string `json:"textSecondary"`
	TextTertiary  string `json:"textTertiary"`
	IconMuted     string `json:"iconMuted"`
	Loader        string `json:"loader"`

	Accent      string `json:"accent"`
	Danger      string `json:"danger"`
	DangerHover string `json:"dangerHover"`
	Success     string `json:"success"`

	Overlay    string `json:"overlay"`
	Scrim      string `json:"scrim"`
	Card       string `json:"card"`
	CardBorder string `json:"cardBorder"`
	Menu       string `json:"menu"`
	MenuBorder string `json:"menuBorder"`
	Shadow     string `json:"shadow"`
	TileBorder string `json:"tileBorder"`
	Glass      string `json:"glass"`

	Primary      string `json:"primary"`
	PrimaryHover string `json:"primaryHover"`
	OnPrimary    string `json:"onPrimary"`
	White        string `json:"white"`
	Black        string `json:"black"`

	// Raycast theme exports use a nested colors object. When present, these
	// fields take precedence over the flat modspace fields.
	Author         string            `json:"author"`
	AuthorUsername string            `json:"authorUsername"`
	Version        string            `json:"version"`
	Appearance     string            `json:"appearance"`
	RaycastColors  raycastColors     `json:"colors"`
	Modspace       map[string]string `json:"modspace,omitempty"`

	colors themeColors
}

type raycastColors struct {
	Background          string `json:"background"`
	BackgroundSecondary string `json:"backgroundSecondary"`
	Text                string `json:"text"`
	Selection           string `json:"selection"`
	Loader              string `json:"loader"`
	Red                 string `json:"red"`
	Orange              string `json:"orange"`
	Yellow              string `json:"yellow"`
	Green               string `json:"green"`
	Blue                string `json:"blue"`
	Purple              string `json:"purple"`
	Magenta             string `json:"magenta"`
}

func (r raycastColors) present() bool {
	return r.Background != "" || r.BackgroundSecondary != "" || r.Text != "" ||
		r.Selection != "" || r.Loader != "" || r.Red != "" || r.Blue != ""
}

var (
	themeCatalog []theme
	activeTheme  theme
	colors       themeColors
)

func init() {
	themeCatalog = loadThemes()
	if len(themeCatalog) == 0 {
		// The embedded catalogue is part of the binary; this only guards a
		// build that omitted it.
		themeCatalog = []theme{fallbackTheme()}
	}
	activeTheme = themeCatalog[0]
	colors = activeTheme.colors
}

// useTheme selects a theme by id for this process.
func useTheme(id string) {
	id = migrateThemeID(id)
	if id == "" {
		id = "modspace"
	}
	for _, th := range themeCatalog {
		if th.ID == id {
			activeTheme = th
			colors = th.colors
			return
		}
	}
	for _, th := range themeCatalog {
		if th.ID == "modspace" {
			activeTheme = th
			colors = th.colors
			return
		}
	}
	activeTheme = themeCatalog[0]
	colors = activeTheme.colors
}

// loadThemes reads the embedded themes and then the user's themes directory.
// User themes with a built-in id are skipped; a new id adds to the picker.
func loadThemes() []theme {
	fallback := fallbackColors()
	var out []theme
	loaded := map[string]bool{}
	entries, err := embeddedThemes.ReadDir("themes")
	if err == nil {
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			data, readErr := embeddedThemes.ReadFile("themes/" + entry.Name())
			if readErr != nil {
				log.Printf("modspace: theme %s: %v", entry.Name(), readErr)
				continue
			}
			th, parseErr := parseTheme(data, fallback, strings.TrimSuffix(entry.Name(), ".json"))
			if parseErr != nil {
				log.Printf("modspace: theme %s: %v", entry.Name(), parseErr)
				continue
			}
			if loaded[th.ID] {
				continue
			}
			loaded[th.ID] = true
			out = append(out, th)
		}
	}
	userDir := filepath.Join(filepath.Dir(configPath()), "themes")
	if names, readErr := os.ReadDir(userDir); readErr == nil {
		for _, entry := range names {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
				continue
			}
			data, readErr := os.ReadFile(filepath.Join(userDir, entry.Name()))
			if readErr != nil {
				log.Printf("modspace: theme %s: %v", entry.Name(), readErr)
				continue
			}
			th, parseErr := parseTheme(data, fallback, strings.TrimSuffix(entry.Name(), ".json"))
			if parseErr != nil {
				log.Printf("modspace: theme %s: %v", entry.Name(), parseErr)
				continue
			}
			if loaded[th.ID] {
				th.ID += "-custom"
				th.Name += " (custom)"
			}
			loaded[th.ID] = true
			out = append(out, th)
		}
	}
	rank := func(id string) int {
		switch id {
		case "modspace":
			return 0
		case "modspace-light":
			return 1
		default:
			return 2
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if rank(out[i].ID) != rank(out[j].ID) {
			return rank(out[i].ID) < rank(out[j].ID)
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func parseTheme(data []byte, fallback themeColors, fileID string) (theme, error) {
	var th theme
	if err := json.Unmarshal(data, &th); err != nil {
		return theme{}, err
	}
	th.ID = strings.TrimSpace(th.ID)
	if th.ID == "" {
		th.ID = fileID
	}
	th.ID = strings.TrimSpace(th.ID)
	if th.ID == "" {
		return theme{}, errors.New("theme has no id")
	}
	if strings.TrimSpace(th.Name) == "" {
		th.Name = th.ID
	}
	if th.RaycastColors.present() {
		th.applyRaycastColors(fallback)
		return th, nil
	}

	c := fallback
	parse := func(value string, target *s.Color, field string) {
		if strings.TrimSpace(value) == "" {
			return
		}
		parsed, err := s.ParseHex(value)
		if err != nil {
			log.Printf("modspace: theme %s: %s: %v", th.ID, field, err)
			return
		}
		*target = parsed
	}
	parse(th.PanelTop, &c.panelTop, "panelTop")
	parse(th.PanelBottom, &c.panelBottom, "panelBottom")
	parse(th.PanelBorder, &c.panelBorder, "panelBorder")
	parse(th.Selection, &c.selection, "selection")
	parse(th.RowHover, &c.rowHover, "rowHover")
	parse(th.MenuHover, &c.menuHover, "menuHover")
	parse(th.ControlFill, &c.controlFill, "controlFill")
	parse(th.ControlHover, &c.controlHover, "controlHover")
	parse(th.Border, &c.border, "border")
	parse(th.BorderSoft, &c.borderSoft, "borderSoft")
	parse(th.TextPrimary, &c.textPrimary, "textPrimary")
	parse(th.TextSecondary, &c.textSecondary, "textSecondary")
	parse(th.TextTertiary, &c.textTertiary, "textTertiary")
	parse(th.IconMuted, &c.iconMuted, "iconMuted")
	parse(th.Loader, &c.loader, "loader")
	parse(th.Accent, &c.accent, "accent")
	parse(th.Danger, &c.danger, "danger")
	parse(th.DangerHover, &c.dangerHover, "dangerHover")
	parse(th.Success, &c.success, "success")
	parse(th.Overlay, &c.overlay, "overlay")
	parse(th.Scrim, &c.scrim, "scrim")
	parse(th.Card, &c.card, "card")
	parse(th.CardBorder, &c.cardBorder, "cardBorder")
	parse(th.Menu, &c.menu, "menu")
	parse(th.MenuBorder, &c.menuBorder, "menuBorder")
	parse(th.Shadow, &c.shadow, "shadow")
	parse(th.TileBorder, &c.tileBorder, "tileBorder")
	parse(th.Glass, &c.glass, "glass")
	parse(th.Primary, &c.primary, "primary")
	parse(th.PrimaryHover, &c.primaryHover, "primaryHover")
	parse(th.OnPrimary, &c.onPrimary, "onPrimary")
	parse(th.White, &c.white, "white")
	parse(th.Black, &c.black, "black")
	if strings.TrimSpace(th.Loader) == "" {
		c.loader = c.textTertiary
	}
	th.colors = c
	return th, nil
}

// applyRaycastColors maps the compact Raycast theme palette onto modspace's
// semantic colors. Raycast exposes fewer roles, so hover, borders and glass
// are derived from its text/background/selection colors.
func (th *theme) applyRaycastColors(fallback themeColors) {
	rc := th.RaycastColors
	if rc.Background == "" {
		rc.Background = "#1e1e2e"
	}
	if rc.Text == "" {
		rc.Text = "#ffffff"
	}
	if rc.BackgroundSecondary == "" {
		rc.BackgroundSecondary = rc.Background
	}
	if rc.Selection == "" {
		rc.Selection = rc.Text
	}
	if rc.Loader == "" {
		rc.Loader = rc.Text
	}
	if rc.Blue == "" {
		rc.Blue = "#89b4fa"
	}
	if rc.Red == "" {
		rc.Red = "#e5484d"
	}
	if rc.Green == "" {
		rc.Green = "#4ade80"
	}

	c := fallback
	apply := func(value string, target *s.Color, alpha float32) {
		if strings.TrimSpace(value) == "" {
			return
		}
		parsed, err := s.ParseHex(value)
		if err != nil {
			log.Printf("modspace: theme %s: Raycast color %q: %v", th.ID, value, err)
			return
		}
		if alpha > 0 && alpha < 1 {
			parsed.A = uint8(float32(parsed.A) * alpha)
		}
		*target = parsed
	}
	dark := !strings.EqualFold(th.Appearance, "light")
	if strings.TrimSpace(th.Appearance) == "" {
		dark = int(fallback.panelTop.R)+int(fallback.panelTop.G)+int(fallback.panelTop.B) < 384
	}
	th.Dark = dark

	apply(rc.Background, &c.panelTop, 0)
	apply(rc.BackgroundSecondary, &c.panelBottom, 0)
	apply(rc.Selection, &c.panelBorder, 0.40)
	apply(rc.Selection, &c.selection, 0.30)
	apply(rc.Text, &c.rowHover, 0.06)
	apply(rc.Text, &c.menuHover, 0.12)
	apply(rc.Text, &c.controlFill, 0.10)
	apply(rc.Text, &c.controlHover, 0.18)
	apply(rc.Text, &c.border, 0.18)
	apply(rc.Text, &c.borderSoft, 0.10)
	apply(rc.Text, &c.textPrimary, 0)
	apply(rc.Text, &c.textSecondary, 0.78)
	apply(rc.Text, &c.textTertiary, 0.66)
	apply(rc.Text, &c.iconMuted, 0.55)
	apply(rc.Loader, &c.loader, 0)
	apply(rc.Blue, &c.accent, 0)
	apply(rc.Red, &c.danger, 0)
	apply(rc.Red, &c.dangerHover, 0.88)
	apply(rc.Green, &c.success, 0)
	if dark {
		apply("#000000", &c.overlay, 0.55)
		apply(rc.Background, &c.scrim, 0.82)
	} else {
		apply("#000000", &c.overlay, 0.25)
		apply(rc.Background, &c.scrim, 0.82)
	}
	apply(rc.BackgroundSecondary, &c.card, 0)
	apply(rc.Selection, &c.cardBorder, 0.30)
	apply(rc.BackgroundSecondary, &c.menu, 0)
	apply(rc.Selection, &c.menuBorder, 0.30)
	apply("#000000", &c.shadow, 0.45)
	apply(rc.Text, &c.tileBorder, 0.22)
	apply(rc.Background, &c.glass, 0.35)
	apply(rc.Blue, &c.primary, 0)
	apply(rc.Blue, &c.primaryHover, 0.86)
	apply(rc.Background, &c.onPrimary, 0)
	apply("#ffffff", &c.white, 0)
	apply("#000000", &c.black, 0)
	th.applyModspaceOverrides(&c)
	th.colors = c
}

// applyModspaceOverrides restores the roles Raycast themes do not expose.
// Raycast ignores the unknown "modspace" object; modspace applies it after
// deriving its defaults.
func (th *theme) applyModspaceOverrides(c *themeColors) {
	targets := map[string]*s.Color{
		"panelTop": &c.panelTop, "panelBottom": &c.panelBottom, "panelBorder": &c.panelBorder,
		"selection": &c.selection, "rowHover": &c.rowHover, "menuHover": &c.menuHover,
		"controlFill": &c.controlFill, "controlHover": &c.controlHover,
		"border": &c.border, "borderSoft": &c.borderSoft,
		"textPrimary": &c.textPrimary, "textSecondary": &c.textSecondary,
		"textTertiary": &c.textTertiary, "iconMuted": &c.iconMuted, "loader": &c.loader,
		"accent": &c.accent, "danger": &c.danger, "dangerHover": &c.dangerHover, "success": &c.success,
		"overlay": &c.overlay, "scrim": &c.scrim, "card": &c.card, "cardBorder": &c.cardBorder,
		"menu": &c.menu, "menuBorder": &c.menuBorder, "shadow": &c.shadow,
		"tileBorder": &c.tileBorder, "glass": &c.glass,
		"primary": &c.primary, "primaryHover": &c.primaryHover, "onPrimary": &c.onPrimary,
		"white": &c.white, "black": &c.black,
	}
	for key, value := range th.Modspace {
		target, ok := targets[key]
		if !ok {
			continue
		}
		parsed, err := s.ParseHex(value)
		if err != nil {
			log.Printf("modspace: theme %s: modspace.%s: %v", th.ID, key, err)
			continue
		}
		*target = parsed
	}
}

func fallbackTheme() theme {
	return theme{
		ID:     "modspace",
		Name:   "modspace Dark",
		Dark:   true,
		colors: fallbackColors(),
	}
}

func fallbackColors() themeColors {
	return themeColors{
		panelTop:      s.Hex("#26262c"),
		panelBottom:   s.Hex("#141417"),
		panelBorder:   s.RGBA(255, 255, 255, 0.12),
		selection:     s.RGBA(255, 255, 255, 0.10),
		rowHover:      s.RGBA(255, 255, 255, 0.055),
		menuHover:     s.RGBA(255, 255, 255, 0.10),
		controlFill:   s.RGBA(255, 255, 255, 0.08),
		controlHover:  s.RGBA(255, 255, 255, 0.14),
		border:        s.RGBA(255, 255, 255, 0.18),
		borderSoft:    s.RGBA(255, 255, 255, 0.10),
		textPrimary:   s.RGBA(255, 255, 255, 1),
		textSecondary: s.RGBA(255, 255, 255, 0.60),
		textTertiary:  s.RGBA(255, 255, 255, 0.40),
		iconMuted:     s.RGBA(255, 255, 255, 0.55),
		loader:        s.RGBA(255, 255, 255, 0.50),
		accent:        s.Hex("#66c7ff"),
		danger:        s.Hex("#e5484d"),
		dangerHover:   s.Hex("#c93b3f"),
		success:       s.Hex("#4ade80"),
		overlay:       s.RGBA(0, 0, 0, 0.45),
		scrim:         s.RGBA(0, 0, 0, 0.34),
		card:          s.RGBA(22, 22, 26, 0.97),
		cardBorder:    s.RGBA(255, 255, 255, 0.10),
		menu:          s.RGBA(30, 30, 34, 0.97),
		menuBorder:    s.RGBA(255, 255, 255, 0.10),
		shadow:        s.RGBA(0, 0, 0, 0.45),
		tileBorder:    s.RGBA(255, 255, 255, 0.22),
		glass:         s.RGBA(0, 0, 0, 0.34),
		primary:       s.RGBA(255, 255, 255, 1),
		primaryHover:  s.RGBA(235, 235, 240, 1),
		onPrimary:     s.RGBA(0, 0, 0, 1),
		white:         s.RGBA(255, 255, 255, 1),
		black:         s.RGBA(0, 0, 0, 1),
	}
}

// themeByID returns a theme from the catalogue.
func themeByID(id string) (theme, bool) {
	for _, th := range themeCatalog {
		if th.ID == id {
			return th, true
		}
	}
	return theme{}, false
}

// themeSummary is used by tests and logs; it avoids printing every color.
func themeSummary(th theme) string {
	return fmt.Sprintf("%s (%s)", th.Name, th.ID)
}
