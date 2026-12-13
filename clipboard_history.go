package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

type clipKind string

const (
	clipText  clipKind = "text"
	clipLink  clipKind = "link"
	clipColor clipKind = "color"
	clipFiles clipKind = "files"
	clipImage clipKind = "image"

	maxClipBytes      = 100 * 1024
	maxClipItems      = 100
	maxClipImageBytes = 8 * 1024 * 1024
	maxClipImages     = 8
)

func clipboardMaxItems(cfg *config) int {
	if cfg != nil && cfg.ClipboardMaxItems > 0 {
		return min(cfg.ClipboardMaxItems, 1000)
	}
	return maxClipItems
}

func clipboardMaxKB(cfg *config) int {
	if cfg != nil && cfg.ClipboardMaxKB > 0 {
		return min(cfg.ClipboardMaxKB, 10240)
	}
	return maxClipBytes / 1024
}

func clipboardMaxBytes(cfg *config) int {
	return clipboardMaxKB(cfg) * 1024
}

var colorClip = regexp.MustCompile(`(?i)^#(?:[0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$`)

type clipItem struct {
	ID       string   `json:"id"`
	Kind     clipKind `json:"kind"`
	Text     string   `json:"text,omitempty"`
	Files    []string `json:"files,omitempty"`
	Image    string   `json:"image,omitempty"`
	ImageW   int      `json:"imageW,omitempty"`
	ImageH   int      `json:"imageH,omitempty"`
	Bytes    int64    `json:"bytes,omitempty"`
	CopiedAt int64    `json:"copiedAt"`
}

type clipHistoryFile struct {
	Items []clipItem `json:"items"`
}

func clipboardHistoryPath() (string, error) {
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "modspace", "clipboard.json"), nil
}

func clipKey(item clipItem) string {
	return string(item.Kind) + "\x00" + item.Text + "\x00" + strings.Join(item.Files, "\x00") + "\x00" + item.Image
}

func makeClipItem(text string, files []string, now time.Time) (clipItem, bool) {
	return makeClipItemLimit(text, files, now, maxClipBytes)
}

func makeClipItemLimit(text string, files []string, now time.Time, limit int) (clipItem, bool) {
	if len(files) > 0 {
		clean := make([]string, 0, len(files))
		for _, file := range files {
			if file = strings.TrimSpace(file); file != "" {
				clean = append(clean, file)
			}
		}
		if len(clean) > 0 {
			item := clipItem{Kind: clipFiles, Files: clean, CopiedAt: now.UnixNano()}
			item.ID = clipID(item)
			return item, true
		}
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return clipItem{}, false
	}
	if limit < 1 {
		limit = maxClipBytes
	}
	if len(text) > limit {
		text = strings.ToValidUTF8(text[:limit], "") + "… (truncated)"
	}
	kind := clipText
	if colorClip.MatchString(text) {
		kind = clipColor
	} else if u, err := url.Parse(text); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" {
		kind = clipLink
	}
	item := clipItem{Kind: kind, Text: text, CopiedAt: now.UnixNano()}
	item.ID = clipID(item)
	return item, true
}

func makeImageClip(data []byte, now time.Time) (clipItem, bool) {
	if len(data) == 0 || len(data) > maxClipImageBytes {
		return clipItem{}, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return clipItem{}, false
	}
	sum := sha1.Sum(data)
	name := hex.EncodeToString(sum[:12]) + ".png"
	item := clipItem{
		Kind:     clipImage,
		Image:    name,
		ImageW:   cfg.Width,
		ImageH:   cfg.Height,
		Bytes:    int64(len(data)),
		CopiedAt: now.UnixNano(),
	}
	item.ID = hex.EncodeToString(sum[:8])
	return item, true
}

func clipID(item clipItem) string {
	sum := sha1.Sum([]byte(clipKey(item)))
	return hex.EncodeToString(sum[:8])
}

func addClip(items []clipItem, item clipItem) []clipItem {
	return addClipLimit(items, item, maxClipItems)
}

func addClipLimit(items []clipItem, item clipItem, maxItems int) []clipItem {
	key := clipKey(item)
	out := make([]clipItem, 0, len(items)+1)
	for _, old := range items {
		if clipKey(old) == key {
			continue
		}
		out = append(out, old)
	}
	out = append([]clipItem{item}, out...)
	if maxItems < 1 {
		maxItems = maxClipItems
	}
	if len(out) > maxItems {
		out = out[:maxItems]
	}
	// Keep only the newest few image entries.
	images := 0
	kept := out[:0]
	for _, old := range out {
		if old.Kind == clipImage {
			images++
			if images > maxClipImages {
				continue
			}
		}
		kept = append(kept, old)
	}
	return kept
}

func loadClipHistory() []clipItem {
	return loadClipHistoryLimit(maxClipItems)
}

func loadClipHistoryLimit(maxItems int) []clipItem {
	path, err := clipboardHistoryPath()
	if err != nil {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var file clipHistoryFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil
	}
	out := make([]clipItem, 0, len(file.Items))
	for _, item := range file.Items {
		if item.Kind == "" || (item.Text == "" && len(item.Files) == 0 && item.Image == "") {
			continue
		}
		if item.ID == "" {
			item.ID = clipID(item)
		}
		out = append(out, item)
		if maxItems > 0 && len(out) == maxItems {
			break
		}
	}
	return out
}

func saveClipHistory(items []clipItem) error {
	path, err := clipboardHistoryPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if len(items) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	data, err := json.Marshal(clipHistoryFile{Items: items})
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func clipPreview(item clipItem) string {
	if item.Kind == clipImage {
		return fmt.Sprintf("Image  ·  %d × %d", item.ImageW, item.ImageH)
	}
	if item.Kind == clipFiles {
		if len(item.Files) == 0 {
			return "Files"
		}
		name := filepath.Base(item.Files[0])
		if len(item.Files) > 1 {
			return fmt.Sprintf("%s  +%d", name, len(item.Files)-1)
		}
		return name
	}
	text := strings.Join(strings.Fields(item.Text), " ")
	if utf8.RuneCountInString(text) > 110 {
		runes := []rune(text)
		text = string(runes[:109]) + "…"
	}
	return text
}

func clipTypeLabel(item clipItem) string {
	switch item.Kind {
	case clipLink:
		return "Link"
	case clipColor:
		return "Color"
	case clipFiles:
		return "Files"
	case clipImage:
		return "Image"
	default:
		return "Text"
	}
}

func clipSizeLabel(item clipItem) string {
	if item.Kind == clipImage {
		return formatClipBytes(item.Bytes)
	}
	if item.Kind == clipFiles {
		if len(item.Files) == 1 {
			return "1 file"
		}
		return fmt.Sprintf("%d files", len(item.Files))
	}
	return fmt.Sprintf("%d chars", utf8.RuneCountInString(item.Text))
}

func formatClipBytes(n int64) string {
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func clipCopiedLabel(unixNano int64) string {
	t := time.Unix(0, unixNano)
	now := time.Now()
	if sameDay(t, now) {
		return "Today at " + t.Format("15:04:05")
	}
	if sameDay(t, now.AddDate(0, 0, -1)) {
		return "Yesterday at " + t.Format("15:04:05")
	}
	return t.Format("Jan 2, 2006 at 15:04")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func clipDayLabel(unixNano int64) string {
	t := time.Unix(0, unixNano)
	now := time.Now()
	switch {
	case sameDay(t, now):
		return "Today"
	case sameDay(t, now.AddDate(0, 0, -1)):
		return "Yesterday"
	default:
		return t.Format("Jan 2, 2006")
	}
}

func clipboardImagesDir() (string, error) {
	path, err := clipboardHistoryPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(path), "clipboard-images"), nil
}

func clipImagePath(name string) (string, error) {
	if filepath.Base(name) != name || name == "" {
		return "", os.ErrInvalid
	}
	dir, err := clipboardImagesDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, name), nil
}

func saveClipImage(item clipItem, data []byte) error {
	path, err := clipImagePath(item.Image)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func readClipImage(item clipItem) ([]byte, error) {
	path, err := clipImagePath(item.Image)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (l *launcher) cleanupClipImages() {
	dir, err := clipboardImagesDir()
	if err != nil {
		return
	}
	keep := map[string]bool{}
	for _, item := range l.clips {
		if item.Kind == clipImage && item.Image != "" {
			keep[item.Image] = true
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || keep[entry.Name()] {
			continue
		}
		_ = os.Remove(filepath.Join(dir, entry.Name()))
	}
}

// clipThumb serves list thumbnails from cache. On a miss it starts a one-off
// decode and repaints when ready; the list never blocks on image decoding.
func (l *launcher) clipThumb(item clipItem, maxSide int) *ui.Bitmap {
	if item.Kind != clipImage {
		return nil
	}
	key := fmt.Sprintf("%s@%d", item.Image, maxSide)
	if bmp := l.clipImageCache[key]; bmp != nil {
		return bmp
	}
	if l.clipImagePending[key] {
		return nil
	}
	if l.clipImagePending == nil {
		l.clipImagePending = map[string]bool{}
	}
	l.clipImagePending[key] = true
	go func() {
		data, err := readClipImage(item)
		var bmp *ui.Bitmap
		if err == nil {
			bmp, _ = ui.DecodeBitmapScaled(data, maxSide)
		}
		apply := func() {
			delete(l.clipImagePending, key)
			if bmp == nil {
				return
			}
			if l.clipImageCache == nil {
				l.clipImageCache = map[string]*ui.Bitmap{}
			}
			l.clipImageCache[key] = bmp
			l.clipRev.Update(func(n int) int { return n + 1 })
		}
		if l.panel != nil {
			l.panel.Update(apply)
		} else {
			apply()
		}
	}()
	return nil
}

func (l *launcher) clipBitmap(item clipItem, maxSide int) *ui.Bitmap {
	if item.Kind != clipImage {
		return nil
	}
	key := fmt.Sprintf("%s@%d", item.Image, maxSide)
	if l.clipImageCache == nil {
		l.clipImageCache = map[string]*ui.Bitmap{}
	}
	if bmp := l.clipImageCache[key]; bmp != nil {
		return bmp
	}
	data, err := readClipImage(item)
	if err != nil {
		return nil
	}
	bmp, err := ui.DecodeBitmapScaled(data, maxSide)
	if err != nil {
		return nil
	}
	l.clipImageCache[key] = bmp
	return bmp
}

func legacyClipboardDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "cue")
}

// migrateLegacyClipboard copies the old history and its images once, before
// the renamed app reads its own data directory.
func migrateLegacyClipboard() {
	newPath, err := clipboardHistoryPath()
	if err != nil {
		return
	}
	if _, err := os.Stat(newPath); err == nil {
		return
	}
	oldDir := legacyClipboardDir()
	if oldDir == "" {
		return
	}
	oldPath := filepath.Join(oldDir, "clipboard.json")
	data, err := os.ReadFile(oldPath)
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(newPath), 0o700); err != nil {
		return
	}
	if err := os.WriteFile(newPath, data, 0o600); err != nil {
		return
	}
	oldImages := filepath.Join(oldDir, "clipboard-images")
	entries, err := os.ReadDir(oldImages)
	if err != nil {
		return
	}
	newImages := filepath.Join(filepath.Dir(newPath), "clipboard-images")
	_ = os.MkdirAll(newImages, 0o700)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if imageData, err := os.ReadFile(filepath.Join(oldImages, entry.Name())); err == nil {
			_ = os.WriteFile(filepath.Join(newImages, entry.Name()), imageData, 0o600)
		}
	}
}

func (l *launcher) loadClips() {
	migrateLegacyClipboard()
	l.clips = loadClipHistoryLimit(clipboardMaxItems(l.cfg))
}

// offersPNG reports whether the clipboard advertises a PNG representation.
// Formats is cheap and does not read the selection, so this avoids starting a
// blocking GDK image read for ordinary text copies.
func offersPNG() bool {
	for _, f := range mygo.Clipboard.Formats() {
		if f == transfer.PNG || string(f) == "image/png" {
			return true
		}
	}
	return false
}

// readClipboardPNG reads the PNG selection natively on X11. GDK's stream
// read can hang for some owners, notably Firefox.
func readClipboardPNG() []byte {
	if !offersPNG() {
		return nil
	}
	if os.Getenv("DISPLAY") != "" {
		// Native X11 selection read. GDK's stream read can hang for some
		// owners, notably Firefox, so it is not a fallback on X11.
		if png := readX11PNG(); len(png) > 0 && validPNG(png) {
			return png
		}
		return nil
	}
	// Wayland and other platforms: use MyGo's native image reader.
	if data, err := mygo.Clipboard.Read(transfer.PNG); err == nil {
		if png, err := data.Read(transfer.PNG); err == nil && len(png) > 0 && validPNG(png) {
			return png
		}
	}
	if png := mygo.Clipboard.ReadImage(); len(png) > 0 && validPNG(png) {
		return png
	}
	return nil
}

// clipboardChanged coalesces the clipboard's several notifications into
// one read, so an image is not captured once per advertised target.
func (l *launcher) clipboardChanged() {
	if l.clipPending {
		return
	}
	l.clipPending = true
	l.after(150*time.Millisecond, func() {
		l.clipPending = false
		l.captureClipboard()
	})
}

func (l *launcher) captureClipboard() {
	files, _ := l.clipReadFiles()
	var item clipItem
	var ok bool
	var imageData []byte
	if len(files) == 0 {
		// Prefer an image representation when the owner provides one.
		// Firefox may also offer text/html, but Copy Image is an image.
		imageData = l.clipReadPNG()
		if len(imageData) > 0 {
			item, ok = makeImageClip(imageData, l.now())
		}
	}
	if !ok {
		text := l.clipReadText()
		if len(files) == 0 && strings.TrimSpace(text) == "" {
			return
		}
		item, ok = makeClipItemLimit(text, files, l.now(), clipboardMaxBytes(l.cfg))
	}
	if !ok {
		return
	}
	key := clipKey(item)
	if key == l.lastClipboardKey && time.Since(l.lastClipboardAt) < 2*time.Second {
		return
	}
	if item.Kind == clipImage {
		if err := saveClipImage(item, imageData); err != nil {
			return
		}
	}
	l.clips = addClipLimit(l.clips, item, clipboardMaxItems(l.cfg))
	l.cleanupClipImages()
	l.clipRev.Update(func(n int) int { return n + 1 })
	_ = saveClipHistory(l.clips)
}

func (l *launcher) clearClips() {
	l.clips = nil
	l.clipChosen.Set("")
	l.clipRev.Update(func(n int) int { return n + 1 })
	_ = saveClipHistory(nil)
	l.cleanupClipImages()
	l.clipImageCache = nil
	l.clipImagePending = map[string]bool{}
	l.showToast("Clipboard history cleared", toastPlain)
}

func (l *launcher) copyClip(item clipItem) {
	key := clipKey(item)
	l.lastClipboardKey = key
	l.lastClipboardAt = time.Now()
	switch item.Kind {
	case clipFiles:
		_ = l.clipWriteFiles(item.Files...)
	case clipImage:
		if data, err := readClipImage(item); err == nil {
			_ = l.clipWriteImage(data)
		}
	default:
		l.clipWriteText(item.Text)
	}
	l.hide()
}

func filterClips(items []clipItem, query string, kind clipKind) []clipItem {
	q := fold(query)
	out := make([]clipItem, 0, len(items))
	for _, item := range items {
		if kind != "" && item.Kind != kind {
			continue
		}
		if q != "" {
			text := fold(clipPreview(item) + " " + item.Text + " " + strings.Join(item.Files, " ") + " " + clipTypeLabel(item))
			if !strings.Contains(text, q) {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}
