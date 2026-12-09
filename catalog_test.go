package main

import "testing"

func TestBuildSectionsEmpty(t *testing.T) {
	cfg := defaultConfig()
	all := []entry{
		{id: "app:a", kind: kindApp, name: "Alpha"},
		{id: "app:b", kind: kindApp, name: "Bravo"},
		{id: "app:c", kind: kindApp, name: "Charlie"},
		{id: "cmd:terminal", kind: kindCommand, name: "Open Terminal"},
		{id: "cmd:files", kind: kindCommand, name: "Open Files"},
	}
	cfg.Favorites = []string{"app:b"}
	secs := buildSections(all, "", cfg.Favorites, cfg, nowForTest(), nil)
	if len(secs) < 2 || secs[0].id != "favorites" || secs[0].entries[0].id != "app:b" {
		t.Fatalf("sections: %+v", secs)
	}
	var flatIDs []string
	for _, sec := range secs {
		for _, e := range sec.entries {
			flatIDs = append(flatIDs, e.id)
		}
	}
	// Favorites and Suggestions are shortcuts: no row appears twice.
	seen := map[string]bool{}
	for _, id := range flatIDs {
		if seen[id] {
			t.Errorf("%s appears twice", id)
		}
		seen[id] = true
	}
	if !seen["app:a"] || !seen["app:c"] || !seen["cmd:terminal"] {
		t.Errorf("missing entries: %v", flatIDs)
	}
}

func TestBuildSectionsSearch(t *testing.T) {
	cfg := defaultConfig()
	all := []entry{
		{id: "app:code", kind: kindApp, name: "Code - OSS"},
		{id: "app:peek", kind: kindApp, name: "Peek"},
	}
	secs := buildSections(all, "code", nil, cfg, nowForTest(), nil)
	if len(secs) == 0 || secs[0].title != "Results" || len(secs[0].entries) != 1 || secs[0].entries[0].name != "Code - OSS" {
		t.Fatalf("sections: %+v", secs)
	}
	// A URL is a fallback of its own.
	secs = buildSections(all, "github.com", nil, cfg, nowForTest(), nil)
	if len(secs) != 1 || secs[0].id != "fallbacks" || len(secs[0].entries) != 2 {
		t.Fatalf("url sections: %+v", secs)
	}
}

func TestRowsAreKeyedAndUnique(t *testing.T) {
	secs := []launcherSection{
		{id: "a", title: "A", entries: []entry{{id: "e1"}, {id: "e2"}}},
		{id: "b", title: "B", entries: []entry{{id: "e3"}}},
	}
	rows := buildRows(secs)
	if len(rows) != 5 {
		t.Fatalf("rows: %+v", rows)
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if seen[r.key] {
			t.Errorf("duplicate key %q", r.key)
		}
		seen[r.key] = true
	}
}
