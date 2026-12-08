package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"  Café  ":           "cafe",
		"Visual Studio Code": "visual studio code",
		"ＶＳＣ":                "vsc",
		"Über":               "uber",
	} {
		if got := fold(in); got != want {
			t.Errorf("fold(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMatch(t *testing.T) {
	for _, tc := range []struct {
		name  string
		query string
		ok    bool
	}{
		{"Code - OSS", "code", true},
		{"Visual Studio Code", "vsc", true},
		{"Visual Studio Code", "code", true},
		{"Xcode", "code", true},
		{"Peek", "code", false}, // a subsequence across a phrase must not match
		{"Telegram", "term", false},
		{"Open Terminal", "term", true},
		{"Google Chrome", "chrome", true},
		{"Zed", "zzz", false},
	} {
		if _, ok := scoreField(tc.name, fold(tc.query), true); ok != tc.ok {
			t.Errorf("scoreField(%q, %q) ok = %v, want %v", tc.name, tc.query, ok, tc.ok)
		}
	}
}

func TestRankPlacesExactNamesFirst(t *testing.T) {
	cfg := defaultConfig()
	entries := []entry{
		{id: "cmd:settings", kind: kindCommand, name: "System Settings", subtitle: "Command"},
		{id: "app:code", kind: kindApp, name: "Code - OSS", subtitle: "Application"},
		{id: "app:vsc", kind: kindApp, name: "Visual Studio Code", subtitle: "Application"},
		{id: "app:peek", kind: kindApp, name: "Peek", subtitle: "Application"},
	}
	got := rank(entries, "code", cfg, nowForTest())
	if len(got) == 0 || got[0].name != "Code - OSS" {
		t.Fatalf("ranking: %v", names(got))
	}
	for _, e := range got {
		if e.name == "Peek" {
			t.Fatalf("Peek should not match code: %v", names(got))
		}
	}
}

func TestDetectURL(t *testing.T) {
	for _, tc := range []struct {
		query string
		url   string
		ok    bool
	}{
		{"https://example.com/a", "https://example.com/a", true},
		{"github.com", "https://github.com", true},
		{"localhost:3000", "", false},
		{"hello world", "", false},
		{"code", "", false},
		{"not a url.com/x y", "", false},
	} {
		got, ok := detectURL(tc.query)
		if ok != tc.ok || got != tc.url {
			t.Errorf("detectURL(%q) = %q, %v; want %q, %v", tc.query, got, ok, tc.url, tc.ok)
		}
	}
}

func TestAppEntriesSkipModspaceAndDedupe(t *testing.T) {
	apps := []mygo.InstalledApp{
		{Name: "Firefox", ID: "firefox.desktop", Path: "/a/firefox.desktop"},
		{Name: "Firefox", ID: "firefox.desktop", Path: "/a/firefox.desktop"},
		{Name: "modspace", ID: "dev.modspace.launcher.desktop", Path: "/a/modspace.desktop"},
	}
	got := appEntries(apps)
	if len(got) != 1 || got[0].name != "Firefox" {
		t.Fatalf("apps: %+v", got)
	}
	if !strings.HasPrefix(got[0].id, "app:") {
		t.Errorf("id %q", got[0].id)
	}
}
