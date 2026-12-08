package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestAppCacheRoundTrip(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	apps := []mygo.InstalledApp{
		{Name: "Firefox", ID: "firefox.desktop", Path: "/apps/firefox.desktop"},
		{Name: "Terminal", ID: "terminal.desktop", Path: "/apps/terminal.desktop"},
	}
	if err := saveAppCache(apps); err != nil {
		t.Fatal(err)
	}
	got, savedAt, ok := loadAppCache()
	if !ok {
		t.Fatal("cache did not load")
	}
	if len(got) != 2 || got[0].Name != "Firefox" || got[1].Path != "/apps/terminal.desktop" {
		t.Fatalf("cached apps: %+v", got)
	}
	if time.Since(savedAt) > time.Minute {
		t.Fatalf("savedAt = %v", savedAt)
	}
}

func TestAppCacheRejectsCorruptFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	path, err := appCachePath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"apps":`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := loadAppCache(); ok {
		t.Fatal("corrupt cache was accepted")
	}
}

func TestIconCacheRoundTrip(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	saveCachedIcon("/apps/firefox.desktop", 33, "Papirus", []byte("png"))
	got, ok := loadCachedIcon("/apps/firefox.desktop", 33, "Papirus")
	if !ok || string(got) != "png" {
		t.Fatalf("icon cache = %q, %v", got, ok)
	}
	if _, ok := loadCachedIcon("/apps/firefox.desktop", 34, "Papirus"); ok {
		t.Fatal("icon cache ignored the pixel size")
	}
}

func TestIconCacheThemeSeparated(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	saveCachedIcon("/apps/firefox.desktop", 33, "Papirus", []byte("papirus"))
	if _, ok := loadCachedIcon("/apps/firefox.desktop", 33, "Adwaita"); ok {
		t.Fatal("icon from another theme was reused")
	}
	saveCachedIcon("/apps/firefox.desktop", 33, "Adwaita", []byte("adwaita"))
	got, ok := loadCachedIcon("/apps/firefox.desktop", 33, "Adwaita")
	if !ok || string(got) != "adwaita" {
		t.Fatalf("adwaita icon = %q, %v", got, ok)
	}
}

func TestMigrateLegacyCache(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	old := filepath.Join(base, "cue")
	if err := os.MkdirAll(filepath.Join(old, "icons"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "apps.json"), []byte(`{"version":1,"apps":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "icons", "a.png"), []byte("png"), 0o644); err != nil {
		t.Fatal(err)
	}
	migrateLegacyCache()
	if _, err := os.Stat(filepath.Join(base, "modspace", "apps.json")); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filepath.Join(base, "modspace", "icons", "a.png")); err != nil || string(data) != "png" {
		t.Fatalf("icon = %q, %v", data, err)
	}
}
