package main

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemeCatalog(t *testing.T) {
	for _, id := range []string{"modspace", "modspace-light", "catppuccin-mocha", "catppuccin-latte", "monokai"} {
		if _, ok := themeByID(id); !ok {
			t.Errorf("theme %q is missing", id)
		}
	}
	if len(themeCatalog) < 5 {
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
	_, _, tt := testLauncher(t)
	if err := tt.Focus("Search apps and commands"); err != nil {
		t.Fatal(err)
	}
	tt.Type("modspace preferences")
	tt.Frame()
	tt.Key(0, ui.KeyEnter) // Enter opens the selected Preferences command.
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
