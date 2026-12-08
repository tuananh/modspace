package main

import "testing"

func TestGlassLevels(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want glassLevel
		id   string
	}{
		{"off", glassOff, "off"},
		{"subtle", glassSubtle, "subtle"},
		{"", glassRegular, "regular"},
		{"nonsense", glassRegular, "regular"},
		{"strong", glassStrong, "strong"},
	} {
		got := parseGlassLevel(tc.in)
		if got != tc.want {
			t.Errorf("parseGlassLevel(%q) = %v, want %v", tc.in, got, tc.want)
		}
		if glassLevelID(got) != tc.id {
			t.Errorf("glassLevelID(%v) = %q, want %q", got, glassLevelID(got), tc.id)
		}
	}
}

func TestGlassMaterials(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	cfg.Glass = "off"
	if _, ok := l.glassMaterial(false); ok {
		t.Fatal("Off produced a glass material")
	}
	cfg.Glass = "regular"
	regular, ok := l.glassMaterial(false)
	if !ok {
		t.Fatal("Regular produced no glass material")
	}
	cfg.Glass = "strong"
	strong, ok := l.glassMaterial(false)
	if !ok {
		t.Fatal("Strong produced no glass material")
	}
	if strong.Clarity >= regular.Clarity {
		t.Fatal("Strong should be less clear than Regular")
	}
	if strong.Tint.A <= regular.Tint.A {
		t.Fatal("Strong should tint more than Regular")
	}
}

func TestApplyGlassLevel(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	l.applyGlassLevel("subtle")
	if cfg.Glass != "subtle" {
		t.Fatalf("glass = %q", cfg.Glass)
	}
}
