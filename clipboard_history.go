package main

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
)

type clipKind string

const (
	clipText  clipKind = "text"
	clipLink  clipKind = "link"
	clipColor clipKind = "color"
	clipFiles clipKind = "files"

	maxClipBytes = 100 * 1024
	maxClipItems = 100
)

var colorClip = regexp.MustCompile(`(?i)^#(?:[0-9a-f]{3,4}|[0-9a-f]{6}|[0-9a-f]{8})$`)

type clipItem struct {
	ID       string   `json:"id"`
	Kind     clipKind `json:"kind"`
	Text     string   `json:"text,omitempty"`
	Files    []string `json:"files,omitempty"`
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
	return filepath.Join(dir, "cue", "clipboard.json"), nil
}

func clipKey(item clipItem) string {
	return string(item.Kind) + "\x00" + item.Text + "\x00" + strings.Join(item.Files, "\x00")
}

func makeClipItem(text string, files []string, now time.Time) (clipItem, bool) {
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
	if len(text) > maxClipBytes {
		text = strings.ToValidUTF8(text[:maxClipBytes], "") + "… (truncated)"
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

func clipID(item clipItem) string {
	sum := sha1.Sum([]byte(clipKey(item)))
	return hex.EncodeToString(sum[:8])
}

func addClip(items []clipItem, item clipItem) []clipItem {
	key := clipKey(item)
	out := make([]clipItem, 0, len(items)+1)
	for _, old := range items {
		if clipKey(old) == key {
			continue
		}
		out = append(out, old)
	}
	out = append([]clipItem{item}, out...)
	if len(out) > maxClipItems {
		out = out[:maxClipItems]
	}
	return out
}

func loadClipHistory() []clipItem {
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
		if item.Kind == "" || (item.Text == "" && len(item.Files) == 0) {
			continue
		}
		if item.ID == "" {
			item.ID = clipID(item)
		}
		out = append(out, item)
		if len(out) == maxClipItems {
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
	default:
		return "Text"
	}
}

func clipSizeLabel(item clipItem) string {
	if item.Kind == clipFiles {
		if len(item.Files) == 1 {
			return "1 file"
		}
		return fmt.Sprintf("%d files", len(item.Files))
	}
	return fmt.Sprintf("%d chars", utf8.RuneCountInString(item.Text))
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

func (l *launcher) loadClips() {
	l.clips = loadClipHistory()
}

func (l *launcher) captureClipboard() {
	files, _ := mygo.Clipboard.ReadFiles()
	text := mygo.Clipboard.ReadText()
	if len(files) == 0 && strings.TrimSpace(text) == "" {
		return
	}
	item, ok := makeClipItem(text, files, l.now())
	if !ok {
		return
	}
	key := clipKey(item)
	if key == l.lastClipboardKey && time.Since(l.lastClipboardAt) < 2*time.Second {
		return
	}
	l.clips = addClip(l.clips, item)
	l.clipRev.Update(func(n int) int { return n + 1 })
	_ = saveClipHistory(l.clips)
}

func (l *launcher) clearClips() {
	l.clips = nil
	l.clipChosen.Set("")
	l.clipRev.Update(func(n int) int { return n + 1 })
	_ = saveClipHistory(nil)
	l.showToast("Clipboard history cleared", toastPlain)
}

func (l *launcher) copyClip(item clipItem) {
	key := clipKey(item)
	l.lastClipboardKey = key
	l.lastClipboardAt = time.Now()
	if item.Kind == clipFiles {
		_ = mygo.Clipboard.WriteFiles(item.Files...)
	} else {
		mygo.Clipboard.WriteText(item.Text)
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
