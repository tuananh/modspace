package main

import (
	"encoding/json"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestThemeCatalog(t *testing.T) {
	for _, id := range []string{"modspace", "modspace-light", "catppuccin-mocha", "catppuccin-latte", "monokai", "github-light", "github-dark"} {
		if _, ok := themeByID(id); !ok {
			t.Errorf("theme %q is missing", id)
		}
	}
	if len(themeCatalog) < 7 {
		t.Fatalf("theme catalogue has %d themes", len(themeCatalog))
	}
}

func TestThemeFallbackAndUse(t *testing.T) {
	th, err := parseTheme([]byte(`{
		"id": "partial",
		"name": "Partial",
		"panelTop": "#101010",
		"textPrimary": "#eeeeee"
	}`), fallbackColors(), "partial")
	if err != nil {
		t.Fatal(err)
	}
	if th.colors.panelTop != fallbackFromHex(t, "#101010") {
		t.Error("panelTop was not parsed")
	}
	if th.colors.textPrimary != fallbackFromHex(t, "#eeeeee") {
		t.Error("textPrimary was not parsed")
	}
	if th.colors.panelBottom == th.colors.panelTop {
		t.Error("missing panelBottom did not use the fallback")
	}

	before := activeTheme.ID
	defer useTheme(before)
	useTheme("monokai")
	if activeTheme.ID != "monokai" {
		t.Fatalf("active theme = %q", activeTheme.ID)
	}
	if colors.panelTop == fallbackColors().panelTop {
		t.Error("monokai did not change the palette")
	}
}

func TestApplyTheme(t *testing.T) {
	before := activeTheme.ID
	defer useTheme(before)
	l, cfg, _ := testLauncher(t)
	l.applyTheme("monokai")
	if cfg.Theme != "monokai" {
		t.Fatalf("theme = %q", cfg.Theme)
	}
	if activeTheme.ID != "monokai" {
		t.Fatalf("active theme = %q", activeTheme.ID)
	}
}

func TestViewThemePicker(t *testing.T) {
	l, _, _ := testLauncher(t)
	tt := settingsTester(t, l)
	if err := tt.Click("Appearance"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("modspace Dark") {
		t.Fatalf("no theme dropdown: %v", tt.Texts())
	}
	if !tt.HasText("Glass") {
		t.Fatalf("no glass setting: %v", tt.Texts())
	}
	if !tt.HasText("Renderer") {
		t.Fatalf("no renderer setting: %v", tt.Texts())
	}
	for _, text := range tt.Texts() {
		if strings.Contains(text, "Restart modspace") {
			t.Fatalf("renderer notice appeared on open: %q", text)
		}
	}
	if err := tt.Click("Theme"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Catppuccin Mocha") || !tt.HasText("modspace Light") || !tt.HasText("Monokai") {
		t.Fatalf("no theme choices: %v", tt.Texts())
	}
}

func fallbackFromHex(t *testing.T, hex string) (c s.Color) {
	t.Helper()
	parsed, err := parseTheme([]byte(`{"id":"x","panelTop":"`+hex+`"}`), fallbackColors(), "x")
	if err != nil {
		t.Fatal(err)
	}
	return parsed.colors.panelTop
}

func TestRaycastThemeFormat(t *testing.T) {
	data := []byte(`{
		"author": "Catppuccin",
		"authorUsername": "catppuccin-org",
		"version": "1",
		"name": "Catppuccin Mocha",
		"appearance": "dark",
		"colors": {
			"background": "#1E1E2E",
			"backgroundSecondary": "#1E1E2E",
			"text": "#CDD6F4",
			"selection": "#6C7086",
			"loader": "#7F849C",
			"red": "#F38BA8",
			"orange": "#FAB387",
			"yellow": "#F9E2AF",
			"green": "#A6E3A1",
			"blue": "#89B4FA",
			"purple": "#B4BEFE",
			"magenta": "#CBA6F7"
		}
	}`)
	th, err := parseTheme(data, fallbackColors(), "raycast-mocha")
	if err != nil {
		t.Fatal(err)
	}
	if th.ID != "raycast-mocha" || th.Name != "Catppuccin Mocha" || !th.Dark {
		t.Fatalf("theme metadata = %q %q dark=%v", th.ID, th.Name, th.Dark)
	}
	if th.colors.panelTop != fallbackFromHex(t, "#1e1e2e") {
		t.Error("background was not mapped to panelTop")
	}
	if th.colors.panelBottom != fallbackFromHex(t, "#1e1e2e") {
		t.Error("backgroundSecondary was not mapped to panelBottom")
	}
	if th.colors.textPrimary != fallbackFromHex(t, "#cdd6f4") {
		t.Error("text was not mapped to textPrimary")
	}
	if th.colors.accent != fallbackFromHex(t, "#89b4fa") {
		t.Error("blue was not mapped to accent")
	}
	if th.colors.danger != fallbackFromHex(t, "#f38ba8") {
		t.Error("red was not mapped to danger")
	}
	selection := th.colors.selection
	if selection.R != 0x6c || selection.G != 0x70 || selection.B != 0x86 {
		t.Errorf("selection rgb = %02x%02x%02x", selection.R, selection.G, selection.B)
	}
	if selection.A < 70 || selection.A > 85 {
		t.Errorf("selection alpha = %d, want a readable translucent value", selection.A)
	}
	if th.colors.loader != fallbackFromHex(t, "#7f849c") {
		t.Error("loader was not mapped to the loader role")
	}
	if th.colors.textSecondary == th.colors.loader {
		t.Error("loader must not be used as body/secondary text")
	}
}

func TestEmbeddedThemesUseRaycastFormat(t *testing.T) {
	entries, err := embeddedThemes.ReadDir("themes")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, err := embeddedThemes.ReadFile("themes/" + entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		var raw struct {
			Name       string         `json:"name"`
			Appearance string         `json:"appearance"`
			Colors     map[string]any `json:"colors"`
		}
		if err := json.Unmarshal(data, &raw); err != nil {
			t.Fatalf("%s: %v", entry.Name(), err)
		}
		if raw.Name == "" || raw.Appearance == "" || len(raw.Colors) == 0 {
			t.Errorf("%s is not a Raycast theme", entry.Name())
		}
	}
}

func TestRaycastModspaceOverrides(t *testing.T) {
	th, err := parseTheme([]byte(`{
		"name": "Override",
		"appearance": "dark",
		"colors": {
			"background": "#101010",
			"text": "#ffffff",
			"selection": "#ffffff",
			"loader": "#888888"
		},
		"modspace": {
			"selection": "#11223344",
			"panelBorder": "#abcdef80",
			"textSecondary": "#cccccc"
		}
	}`), fallbackColors(), "override")
	if err != nil {
		t.Fatal(err)
	}
	if got := th.colors.selection; got.R != 0x11 || got.G != 0x22 || got.B != 0x33 || got.A != 0x44 {
		t.Errorf("selection override = %+v", got)
	}
	if got := th.colors.panelBorder; got.R != 0xab || got.A != 0x80 {
		t.Errorf("panelBorder override = %+v", got)
	}
	if th.colors.textSecondary != fallbackFromHex(t, "#cccccc") {
		t.Error("textSecondary override was not applied")
	}
}

func TestEmbeddedModspaceOverrides(t *testing.T) {
	th, ok := themeByID("modspace")
	if !ok {
		t.Fatal("modspace theme missing")
	}
	if th.colors.selection != fallbackFromHex(t, "#ffffff1f") {
		t.Error("built-in modspace override was not applied")
	}
	if th.colors.panelBorder != fallbackFromHex(t, "#ffffff33") {
		t.Error("built-in border override was not applied")
	}
}
