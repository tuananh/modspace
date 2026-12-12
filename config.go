package main

import (
	"encoding/json"
	"errors"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// usage is how often and how recently a launcher entry was opened: the
// frecency that orders Suggestions and breaks ties in a search.
type usage struct {
	Count int   `json:"count"`
	Last  int64 `json:"last"` // Unix seconds
}

// config is modspace's state on disk, under $XDG_CONFIG_HOME/modspace/config.json.
type config struct {
	Version   int              `json:"version"`
	Shortcut  string           `json:"shortcut,omitempty"`
	Favorites []string         `json:"favorites,omitempty"`
	Usage     map[string]usage `json:"usage,omitempty"`
	// Scale overrides the display-derived interface scale (0 picks it).
	Scale float64 `json:"scale,omitempty"`
	// Theme is the id of the selected JSON theme; empty means "modspace".
	Theme string `json:"theme,omitempty"`
	// Glass is the Liquid Glass level: off, subtle, regular or strong.
	Glass string `json:"glass,omitempty"`
	// Renderer is "gpu" (the default) or "cpu" (lower memory).
	Renderer string `json:"renderer,omitempty"`
	// SquareCorners removes the palette's rounded window shape. It is the
	// default; false keeps the 12-point rounded window.
	SquareCorners bool `json:"squareCorners"`
	// ClipboardMaxItems and ClipboardMaxKB cap clipboard history. Zero means
	// the built-in defaults (100 entries, 100 KB of text).
	ClipboardMaxItems int `json:"clipboardMaxItems,omitempty"`
	ClipboardMaxKB    int `json:"clipboardMaxKB,omitempty"`
	// PinnedEmoji are the emoji characters shown above the emoji grid.
	PinnedEmoji []string `json:"pinnedEmoji,omitempty"`
	// RecentEmoji are the last emoji copied, newest first.
	RecentEmoji []string `json:"recentEmoji,omitempty"`
	// AI settings for the Quick AI view. The key is stored locally with the
	// rest of the config, which is written mode 0600.
	AIKey       string      `json:"aiKey,omitempty"`
	AIBaseURL   string      `json:"aiBaseURL,omitempty"`
	AIModel     string      `json:"aiModel,omitempty"`
	AIModels    []string    `json:"aiModels,omitempty"`
	AIReasoning string      `json:"aiReasoning,omitempty"`
	AICommands  []aiCommand `json:"aiCommands,omitempty"`
	// EmojiTone is the default skin tone: default, light, medium-light,
	// medium, medium-dark or dark.
	EmojiTone string `json:"emojiTone,omitempty"`
	// Window position, saved when the palette is dismissed.
	WindowX   int  `json:"windowX,omitempty"`
	WindowY   int  `json:"windowY,omitempty"`
	WindowSet bool `json:"windowSet,omitempty"`
	// WeatherPlace is the persisted default location for the Weather view.
	WeatherPlace *weatherPlace `json:"weatherPlace,omitempty"`
	// WeatherUnits is "c" or "f"; empty means Celsius.
	WeatherUnits string `json:"weatherUnits,omitempty"`
	// ExtensionsEnabled turns on the experimental Raycast extension system.
	// It is off by default.
	ExtensionsEnabled bool `json:"extensionsEnabled,omitempty"`
	// Extensions are installed extension records.
	Extensions []installedExtension `json:"extensions,omitempty"`
	// Seeded records that the first run suggested favorites, so removing
	// every favorite does not bring them back.
	Seeded bool `json:"seeded,omitempty"`

	path string
	mu   sync.Mutex
}

type installedExtension struct {
	URL     string `json:"url"`
	Slug    string `json:"slug"`
	Name    string `json:"name"`
	Dir     string `json:"dir,omitempty"`
	Command string `json:"command,omitempty"`
}

func defaultConfig() *config {
	return &config{Version: 1, Usage: map[string]usage{}, SquareCorners: true, WeatherUnits: "c"}
}

// legacyConfigPath is the old app's config, read once to migrate settings.
func legacyConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "cue", "config.json")
}

func migrateThemeID(id string) string {
	switch id {
	case "cue":
		return "modspace"
	case "cue-light":
		return "modspace-light"
	default:
		return id
	}
}

// configPath is $XDG_CONFIG_HOME/modspace/config.json.
func configPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "modspace", "config.json")
}

// loadConfig reads the saved state. A missing file is a fresh start, and
// an unreadable one is moved aside rather than silently overwritten.
func loadConfig(path string) *config {
	c := defaultConfig()
	c.path = path
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if legacy := legacyConfigPath(); legacy != path {
			if legacyData, legacyErr := os.ReadFile(legacy); legacyErr == nil {
				if legacyErr := json.Unmarshal(legacyData, c); legacyErr == nil {
					c.path = path
					c.Theme = migrateThemeID(c.Theme)
					if c.Usage == nil {
						c.Usage = map[string]usage{}
					}
					c.Favorites = dedupeStrings(c.Favorites)
					_ = c.save()
					return c
				}
			}
		}
		return c
	}
	if err != nil {
		log.Printf("modspace: reading %s: %v", path, err)
		return c
	}
	if err := json.Unmarshal(data, c); err != nil {
		log.Printf("modspace: %s is corrupt (%v); starting fresh", path, err)
		_ = os.Rename(path, path+".bad")
		fresh := defaultConfig()
		fresh.path = path
		return fresh
	}
	c.path = path
	if c.Version == 0 {
		c.Version = 1
	}
	if c.Usage == nil {
		c.Usage = map[string]usage{}
	}
	c.Favorites = dedupeStrings(c.Favorites)
	return c
}

func (c *config) hasExtension(slug string) bool {
	for _, ext := range c.Extensions {
		if ext.Slug == slug {
			return true
		}
	}
	return false
}

func (c *config) installExtension(ext installedExtension) {
	if ext.Slug == "" || c.hasExtension(ext.Slug) {
		return
	}
	c.Extensions = append(c.Extensions, ext)
	_ = c.save()
}

func (c *config) removeExtension(slug string) {
	for i, ext := range c.Extensions {
		if ext.Slug == slug {
			c.Extensions = append(c.Extensions[:i], c.Extensions[i+1:]...)
			_ = c.save()
			return
		}
	}
}

// save writes the state through a temporary file so a crash cannot leave a
// half-written config behind.
func (c *config) save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := c.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, c.path); err != nil {
		return err
	}
	return os.Chmod(c.path, 0o600)
}

func (c *config) isFavorite(id string) bool {
	for _, f := range c.Favorites {
		if f == id {
			return true
		}
	}
	return false
}

// toggleFavorite adds or removes id and reports whether it is now kept.
func (c *config) toggleFavorite(id string) bool {
	if id == "" {
		return false
	}
	c.Seeded = true
	if i := indexOf(c.Favorites, id); i >= 0 {
		c.Favorites = append(c.Favorites[:i], c.Favorites[i+1:]...)
		_ = c.save()
		return false
	}
	c.Favorites = append(c.Favorites, id)
	_ = c.save()
	return true
}

// moveFavorite moves id one place earlier (-1) or later (+1) in Favorites.
func (c *config) moveFavorite(id string, by int) bool {
	i := indexOf(c.Favorites, id)
	if i < 0 || by == 0 {
		return false
	}
	j := i + by
	if j < 0 || j >= len(c.Favorites) {
		return false
	}
	c.Favorites[i], c.Favorites[j] = c.Favorites[j], c.Favorites[i]
	_ = c.save()
	return true
}

func (c *config) favoriteIndex(id string) int { return indexOf(c.Favorites, id) }

// recordUse counts one opening of id.
func (c *config) recordUse(id string, now time.Time) {
	if id == "" {
		return
	}
	if c.Usage == nil {
		c.Usage = map[string]usage{}
	}
	u := c.Usage[id]
	u.Count++
	u.Last = now.Unix()
	c.Usage[id] = u
	_ = c.save()
}

// frecency reports how strongly id has earned its place, from 0 up.
func (c *config) frecency(id string, now time.Time) float64 {
	u, ok := c.Usage[id]
	if !ok {
		return 0
	}
	age := now.Sub(time.Unix(u.Last, 0)).Hours() / 24
	if age < 0 {
		age = 0
	}
	// A use is worth half as much after about 17 days, and no use ever
	// falls to nothing.
	recency := math.Exp(-age / 17)
	return float64(u.Count) * (0.35 + 0.65*recency)
}

// seedFavorites gives a first run something in Favorites: the well-known
// apps the machine actually has, or the first few apps by name. The user
// edits them with Ctrl+Shift+F afterward.
func (c *config) seedFavorites(entries []entry) {
	if c.Seeded || len(c.Favorites) > 0 {
		return
	}
	c.Seeded = true
	want := []string{
		"firefox", "brave", "chromium", "google chrome",
		"visual studio code", "code", "zed",
		"terminal", "kitty", "alacritty", "konsole", "gnome terminal",
		"files", "nautilus", "thunar", "dolphin",
	}
	used := map[string]bool{}
	for _, name := range want {
		for _, e := range entries {
			if e.kind != kindApp || used[e.id] {
				continue
			}
			if strings.Contains(strings.ToLower(e.name), name) || strings.Contains(strings.ToLower(e.id), name) {
				c.Favorites = append(c.Favorites, e.id)
				used[e.id] = true
				break
			}
		}
		if len(c.Favorites) >= 4 {
			break
		}
	}
	if len(c.Favorites) < 4 {
		for _, e := range entries {
			if e.kind != kindApp || used[e.id] {
				continue
			}
			switch strings.ToLower(e.name) {
			case "settings", "system settings", "software", "help", "welcome":
				continue
			}
			c.Favorites = append(c.Favorites, e.id)
			used[e.id] = true
			if len(c.Favorites) >= 4 {
				break
			}
		}
	}
	_ = c.save()
}

func indexOf(list []string, want string) int {
	for i, v := range list {
		if v == want {
			return i
		}
	}
	return -1
}

func dedupeStrings(list []string) []string {
	seen := make(map[string]bool, len(list))
	out := list[:0]
	for _, v := range list {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}
