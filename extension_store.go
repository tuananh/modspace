package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type extensionManifest struct {
	Name        string                `json:"name"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Icon        string                `json:"icon"`
	Commands    []extensionCommand    `json:"commands"`
	Preferences []extensionPreference `json:"preferences"`
}

type extensionCommand struct {
	Name              string `json:"name"`
	Title             string `json:"title"`
	Subtitle          string `json:"subtitle"`
	Description       string `json:"description"`
	Mode              string `json:"mode"`
	DisabledByDefault bool   `json:"disabledByDefault"`
	Icon              any    `json:"icon"`
}

type extensionPreference struct {
	Name    string `json:"name"`
	Default any    `json:"default"`
	Type    string `json:"type"`
}

type storeEntry struct {
	Name        string             `json:"name"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Status      string             `json:"status"`
	DownloadURL string             `json:"download_url"`
	Commands    []extensionCommand `json:"commands"`
}

func parseRaycastExtensionURL(raw string) (handle, slug string, ok bool) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Host != "www.raycast.com" && u.Host != "raycast.com") {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

func extensionDirectory(slug string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "modspace", "extensions", slug)
}

func installRaycastExtension(rawURL string) (installedExtension, error) {
	handle, slug, ok := parseRaycastExtensionURL(rawURL)
	if !ok {
		return installedExtension{}, fmt.Errorf("expected a Raycast Store URL like https://www.raycast.com/author/extension")
	}
	entry, err := lookupStoreExtension(handle, slug)
	if err != nil {
		return installedExtension{}, err
	}
	if entry.Status != "" && entry.Status != "active" {
		return installedExtension{}, fmt.Errorf("this extension is no longer available")
	}
	if entry.DownloadURL == "" {
		return installedExtension{}, fmt.Errorf("the store did not provide a download")
	}
	data, err := httpGet(entry.DownloadURL, 60*time.Second)
	if err != nil {
		return installedExtension{}, err
	}
	target := extensionDirectory(slug)
	parent := filepath.Dir(target)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return installedExtension{}, err
	}
	tmp, err := os.MkdirTemp(parent, ".install-*")
	if err != nil {
		return installedExtension{}, err
	}
	defer os.RemoveAll(tmp)
	if err := unzip(data, tmp); err != nil {
		return installedExtension{}, err
	}
	root, err := manifestRoot(tmp)
	if err != nil {
		return installedExtension{}, err
	}
	if err := os.RemoveAll(target); err != nil {
		return installedExtension{}, err
	}
	if err := os.Rename(root, target); err != nil {
		return installedExtension{}, err
	}
	manifest, err := readExtensionManifest(target)
	if err != nil {
		return installedExtension{}, err
	}
	name := manifest.Title
	if name == "" {
		name = entry.Title
	}
	if name == "" {
		name = slug
	}
	command := ""
	for _, candidate := range manifest.Commands {
		if !candidate.DisabledByDefault {
			command = candidate.Name
			break
		}
	}
	if command == "" && len(manifest.Commands) > 0 {
		command = manifest.Commands[0].Name
	}
	return installedExtension{URL: rawURL, Slug: slug, Name: name, Dir: target, Command: command}, nil
}

func lookupStoreExtension(handle, slug string) (storeEntry, error) {
	u := fmt.Sprintf("https://www.raycast.com/api/v1/extensions/%s/%s", url.PathEscape(handle), url.PathEscape(slug))
	data, err := httpGet(u, 20*time.Second)
	if err != nil {
		return storeEntry{}, err
	}
	var entry storeEntry
	if err := json.Unmarshal(data, &entry); err != nil {
		return storeEntry{}, fmt.Errorf("store response: %w", err)
	}
	return entry, nil
}

func httpGet(rawURL string, timeout time.Duration) ([]byte, error) {
	client := &http.Client{Timeout: timeout}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "modspace")
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return io.ReadAll(io.LimitReader(res.Body, 100<<20))
}

func unzip(data []byte, target string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, file := range reader.File {
		if strings.HasSuffix(strings.ToLower(file.Name), ".map") {
			continue
		}
		name := filepath.Clean(file.Name)
		if name == "." || strings.HasPrefix(name, "..") || filepath.IsAbs(name) {
			continue
		}
		path := filepath.Join(target, name)
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, file.Mode().Perm())
		if err != nil {
			src.Close()
			return err
		}
		_, copyErr := io.Copy(dst, src)
		src.Close()
		dst.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func manifestRoot(dir string) (string, error) {
	if _, err := os.Stat(filepath.Join(dir, "package.json")); err == nil {
		return dir, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		if _, err := os.Stat(filepath.Join(path, "package.json")); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("download did not contain a Raycast extension")
}

func readExtensionManifest(dir string) (extensionManifest, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return extensionManifest{}, err
	}
	var manifest extensionManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return extensionManifest{}, err
	}
	return manifest, nil
}

func extensionPreferences(manifest extensionManifest) map[string]any {
	out := map[string]any{}
	for _, pref := range manifest.Preferences {
		if pref.Name != "" && pref.Default != nil {
			out[pref.Name] = pref.Default
		}
	}
	return out
}
