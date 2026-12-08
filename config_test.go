package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "modspace", "config.json")
	c := defaultConfig()
	c.path = path
	c.Favorites = []string{"app:a"}
	if c.toggleFavorite("app:b") != true {
		t.Fatal("toggle did not add")
	}
	if c.toggleFavorite("app:a") != false {
		t.Fatal("toggle did not remove")
	}
	got := loadConfig(path)
	if len(got.Favorites) != 1 || got.Favorites[0] != "app:b" {
		t.Fatalf("favorites: %v", got.Favorites)
	}
	if got.isFavorite("app:a") {
		t.Error("app:a came back")
	}
	c.Theme = "monokai"
	c.Glass = "strong"
	c.Renderer = "cpu"
	c.PinnedEmoji = []string{"😀", "🔥"}
	c.EmojiTone = "dark"
	c.WindowX, c.WindowY, c.WindowSet = 120, 80, true
	if err := c.save(); err != nil {
		t.Fatal(err)
	}
	got = loadConfig(path)
	if !got.WindowSet || got.WindowX != 120 || got.WindowY != 80 {
		t.Fatalf("window position: %+v", got)
	}
	if got.Theme != "monokai" {
		t.Fatalf("theme: %q", got.Theme)
	}
	if got.Glass != "strong" {
		t.Fatalf("glass: %q", got.Glass)
	}
	if got.Renderer != "cpu" {
		t.Fatalf("renderer: %q", got.Renderer)
	}
	if len(got.PinnedEmoji) != 2 || got.PinnedEmoji[0] != "😀" {
		t.Fatalf("pinned emoji: %v", got.PinnedEmoji)
	}
	if got.EmojiTone != "dark" {
		t.Fatalf("emoji tone: %q", got.EmojiTone)
	}
}

func TestFavoriteOrder(t *testing.T) {
	c := defaultConfig()
	c.Favorites = []string{"a", "b", "c"}
	if !c.moveFavorite("c", -1) {
		t.Fatal("move failed")
	}
	if got := c.Favorites; got[0] != "a" || got[1] != "c" || got[2] != "b" {
		t.Fatalf("order: %v", got)
	}
	if c.moveFavorite("a", -1) {
		t.Error("moved past the top")
	}
}

func TestCorruptConfigIsSetAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := loadConfig(path)
	if len(c.Favorites) != 0 {
		t.Fatalf("favorites: %v", c.Favorites)
	}
	if _, err := os.Stat(path + ".bad"); err != nil {
		t.Errorf("corrupt file was not kept: %v", err)
	}
}

func TestFrecencyDecays(t *testing.T) {
	c := defaultConfig()
	now := time.Now()
	c.recordUse("app:a", now)
	fresh := c.frecency("app:a", now)
	later := c.frecency("app:a", now.Add(60*24*time.Hour))
	if fresh <= later || later <= 0 {
		t.Fatalf("frecency fresh=%v later=%v", fresh, later)
	}
}
