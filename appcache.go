package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	appCacheVersion = 1
	appCacheTTL     = 5 * time.Minute
)

type cachedApp struct {
	Name string `json:"name"`
	ID   string `json:"id"`
	Path string `json:"path"`
}

type appCacheFile struct {
	Version int         `json:"version"`
	SavedAt int64       `json:"savedAt"`
	Apps    []cachedApp `json:"apps"`
}

func modspaceCacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "modspace"), nil
}

func appCachePath() (string, error) {
	dir, err := modspaceCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "apps.json"), nil
}

// migrateLegacyCache carries the previous warm cache across the rename.
func migrateLegacyCache() {
	newDir, err := modspaceCacheDir()
	if err != nil {
		return
	}
	if _, err := os.Stat(filepath.Join(newDir, "apps.json")); err == nil {
		return
	}
	base, err := os.UserCacheDir()
	if err != nil {
		return
	}
	oldDir := filepath.Join(base, "cue")
	if _, err := os.Stat(filepath.Join(oldDir, "apps.json")); err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Join(newDir, "icons"), 0o755); err != nil {
		return
	}
	if data, err := os.ReadFile(filepath.Join(oldDir, "apps.json")); err == nil {
		_ = os.WriteFile(filepath.Join(newDir, "apps.json"), data, 0o644)
	}
	entries, err := os.ReadDir(filepath.Join(oldDir, "icons"))
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if data, err := os.ReadFile(filepath.Join(oldDir, "icons", entry.Name())); err == nil {
			_ = os.WriteFile(filepath.Join(newDir, "icons", entry.Name()), data, 0o644)
		}
	}
}

func loadAppCache() ([]mygo.InstalledApp, time.Time, bool) {
	path, err := appCachePath()
	if err != nil {
		return nil, time.Time{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, time.Time{}, false
	}
	var cached appCacheFile
	if err := json.Unmarshal(data, &cached); err != nil || cached.Version != appCacheVersion || len(cached.Apps) == 0 {
		return nil, time.Time{}, false
	}
	apps := make([]mygo.InstalledApp, 0, len(cached.Apps))
	for _, app := range cached.Apps {
		if app.Name == "" || app.Path == "" {
			continue
		}
		apps = append(apps, mygo.InstalledApp{Name: app.Name, ID: app.ID, Path: app.Path})
	}
	if len(apps) == 0 {
		return nil, time.Time{}, false
	}
	return apps, time.Unix(cached.SavedAt, 0), true
}

func saveAppCache(apps []mygo.InstalledApp) error {
	if len(apps) == 0 {
		return nil
	}
	path, err := appCachePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	cached := appCacheFile{Version: appCacheVersion, SavedAt: time.Now().Unix(), Apps: make([]cachedApp, 0, len(apps))}
	for _, app := range apps {
		if app.Path == "" || app.Name == "" {
			continue
		}
		cached.Apps = append(cached.Apps, cachedApp{Name: app.Name, ID: app.ID, Path: app.Path})
	}
	if len(cached.Apps) == 0 {
		return nil
	}
	data, err := json.Marshal(cached)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// refreshIconTheme notices a system icon-theme change and drops the
// decoded icons so the next scan asks GTK for the current theme's icons.
func (l *launcher) refreshIconTheme() bool {
	name := iconThemeName()
	if name == "" {
		name = "default"
	}
	changed := l.iconTheme != name
	l.iconTheme = name
	if changed {
		l.iconCache = map[string]*ui.Bitmap{}
		logf("icon theme: %s", name)
	}
	return changed
}

func (l *launcher) iconPixels() int {
	scale := l.displayScale
	if scale < 1 {
		scale = 1
	}
	return int(float64(l.metrics.rowIcon)*scale*1.25 + 0.5)
}

func iconCachePath(appPath string, px int, theme string) (string, error) {
	dir, err := modspaceCacheDir()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(theme + "\x00" + appPath))
	return filepath.Join(dir, "icons", fmt.Sprintf("%x-%d.png", sum[:8], px)), nil
}

func loadCachedIcon(appPath string, px int, theme string) ([]byte, bool) {
	path, err := iconCachePath(appPath, px, theme)
	if err != nil {
		return nil, false
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

func saveCachedIcon(appPath string, px int, theme string, data []byte) {
	if len(data) == 0 {
		return
	}
	path, err := iconCachePath(appPath, px, theme)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, path)
}

// loadCachedIcons fills the icons already on disk and reports whether any
// app is still missing one.
func (l *launcher) loadCachedIcons(entries []entry) ([]entry, bool) {
	px := l.iconPixels()
	missing := false
	for i := range entries {
		if entries[i].kind != kindApp || entries[i].path == "" {
			continue
		}
		if l.iconCache[entries[i].path] != nil {
			entries[i].icon = l.iconCache[entries[i].path]
			continue
		}
		data, ok := loadCachedIcon(entries[i].path, px, l.iconTheme)
		if !ok {
			missing = true
			continue
		}
		bitmap, err := ui.DecodeBitmap(data)
		if err != nil {
			missing = true
			continue
		}
		l.iconCache[entries[i].path] = bitmap
		entries[i].icon = bitmap
	}
	return entries, missing
}

// primeAppCache loads the last app list and its icons before the window is
// built. It reports whether it found a cache, whether that cache is fresh,
// and whether any icons are still missing.
func (l *launcher) primeAppCache() (primed, fresh, missingIcons bool) {
	l.refreshIconTheme()
	apps, savedAt, ok := loadAppCache()
	if !ok {
		return false, false, true
	}
	entries := appEntries(apps)
	entries = append(entries, l.commands...)
	entries, missingIcons = l.loadCachedIcons(entries)
	l.entries.Set(entries)
	l.loading.Set(false)
	l.loadedAt = savedAt
	if !l.cfg.Seeded {
		l.cfg.seedFavorites(entries)
		l.favorites.Set(append([]string(nil), l.cfg.Favorites...))
	}
	fresh = !savedAt.IsZero() && time.Since(savedAt) < appCacheTTL
	return true, fresh, missingIcons
}
