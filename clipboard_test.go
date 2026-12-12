package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"
)

func TestClipClassification(t *testing.T) {
	now := nowForTest()
	for _, tc := range []struct {
		text string
		want clipKind
	}{
		{"hello world", clipText},
		{"https://example.com/a?b=1", clipLink},
		{"#9452FF", clipColor},
		{"#abc", clipColor},
	} {
		item, ok := makeClipItem(tc.text, nil, now)
		if !ok || item.Kind != tc.want {
			t.Errorf("makeClipItem(%q) = %+v, want %s", tc.text, item, tc.want)
		}
	}
	item, ok := makeClipItem("", []string{"/tmp/a.txt", "/tmp/b.txt"}, now)
	if !ok || item.Kind != clipFiles || len(item.Files) != 2 {
		t.Fatalf("file clip = %+v", item)
	}
	if _, ok := makeClipItem("   ", nil, now); ok {
		t.Fatal("whitespace became a clip")
	}
}

func TestClipTruncation(t *testing.T) {
	text := strings.Repeat("x", maxClipBytes+50)
	item, ok := makeClipItem(text, nil, nowForTest())
	if !ok {
		t.Fatal("no clip")
	}
	if len(item.Text) > maxClipBytes+20 || !strings.HasSuffix(item.Text, "(truncated)") {
		t.Fatalf("truncated length = %d, suffix = %q", len(item.Text), item.Text[max(0, len(item.Text)-20):])
	}
}

func TestClipHistoryStorage(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	now := nowForTest()
	a, _ := makeClipItem("first", nil, now)
	b, _ := makeClipItem("second", nil, now.Add(time.Second))
	items := addClip(addClip(nil, a), b)
	items = addClip(items, a) // deduplicate and move to front
	if len(items) != 2 || items[0].Text != "first" {
		t.Fatalf("dedupe: %+v", items)
	}
	if err := saveClipHistory(items); err != nil {
		t.Fatal(err)
	}
	path, _ := clipboardHistoryPath()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
	got := loadClipHistory()
	if len(got) != 2 || got[0].Text != "first" {
		t.Fatalf("loaded: %+v", got)
	}
}

func TestClipCap(t *testing.T) {
	var items []clipItem
	for i := 0; i < maxClipItems+5; i++ {
		item, _ := makeClipItem(string(rune('a'+i%26))+string(rune('a'+i/26)), nil, nowForTest())
		items = addClip(items, item)
	}
	if len(items) != maxClipItems {
		t.Fatalf("cap = %d", len(items))
	}
}

func TestClipFilter(t *testing.T) {
	now := nowForTest()
	link, _ := makeClipItem("https://example.com", nil, now)
	color, _ := makeClipItem("#9452FF", nil, now)
	text, _ := makeClipItem("hello clipboard", nil, now)
	items := []clipItem{link, color, text}
	if got := filterClips(items, "", clipLink); len(got) != 1 || got[0].Kind != clipLink {
		t.Fatalf("link filter: %+v", got)
	}
	if got := filterClips(items, "clipboard", ""); len(got) != 1 || got[0].Kind != clipText {
		t.Fatalf("query filter: %+v", got)
	}
}

func TestClipboardView(t *testing.T) {
	l, _, tt := testLauncher(t)
	link, _ := makeClipItem("https://example.com/docs", nil, nowForTest())
	l.clips = []clipItem{link}
	l.openClipboard()
	tt.Frame()
	if !tt.HasText("Information") || !tt.HasText("Clipboard") || !tt.HasText("Link") {
		t.Fatalf("clipboard view: %v", tt.Texts())
	}
	if !tt.HasText("https://example.com/docs") {
		t.Fatalf("link preview missing: %v", tt.Texts())
	}
}

func testPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 60), G: 80, B: 200, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImageClip(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	data := testPNG(t)
	item, ok := makeImageClip(data, nowForTest())
	if !ok {
		t.Fatal("image was not accepted")
	}
	if item.Kind != clipImage || item.ImageW != 4 || item.ImageH != 3 || item.Bytes == 0 {
		t.Fatalf("image item: %+v", item)
	}
	if err := saveClipImage(item, data); err != nil {
		t.Fatal(err)
	}
	path, err := clipImagePath(item.Image)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("image mode = %o", info.Mode().Perm())
	}
	l, _, _ := testLauncher(t)
	if bmp := l.clipBitmap(item, 64); bmp == nil {
		t.Fatal("image did not decode")
	}
	if got := filterClips([]clipItem{item}, "", clipImage); len(got) != 1 {
		t.Fatalf("image filter: %+v", got)
	}
	if clipTypeLabel(item) != "Image" || clipPreview(item) != "Image  ·  4 × 3" {
		t.Fatalf("image labels: %q %q", clipTypeLabel(item), clipPreview(item))
	}
}

func TestImageClipCap(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var items []clipItem
	data := testPNG(t)
	for i := 0; i < maxClipImages+2; i++ {
		item, _ := makeImageClip(data, nowForTest())
		item.ID = fmt.Sprintf("image-%d", i)
		item.Image = fmt.Sprintf("image-%d.png", i)
		items = addClip(items, item)
	}
	images := 0
	for _, item := range items {
		if item.Kind == clipImage {
			images++
		}
	}
	if images != maxClipImages {
		t.Fatalf("images kept = %d", images)
	}
}

func (l *launcher) clipboardTestHooks(png []byte, text string, files []string) {
	l.clipReadPNG = func() []byte { return png }
	l.clipReadText = func() string { return text }
	l.clipReadFiles = func() ([]string, error) { return files, nil }
}

func TestClipboardCapturePriorityAndDebounce(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	l, _, _ := testLauncher(t)
	l.clips = nil
	png := testPNG(t)
	l.clipboardTestHooks(png, "browser html fallback", nil)
	var pending []func()
	l.after = func(_ time.Duration, fn func()) { pending = append(pending, fn) }
	l.clipboardChanged()
	l.clipboardChanged()
	l.clipboardChanged()
	if len(pending) != 1 {
		t.Fatalf("debounce scheduled %d captures", len(pending))
	}
	pending[0]()
	if len(l.clips) != 1 || l.clips[0].Kind != clipImage {
		t.Fatalf("capture = %+v", l.clips)
	}
	got := loadClipHistory()
	if len(got) != 1 || got[0].Kind != clipImage {
		t.Fatalf("stored = %+v", got)
	}
}

func TestClipboardCaptureText(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	l, _, _ := testLauncher(t)
	l.clipboardTestHooks(nil, "plain text", nil)
	l.after = func(_ time.Duration, fn func()) { fn() }
	l.clipboardChanged()
	if len(l.clips) != 1 || l.clips[0].Kind != clipText || l.clips[0].Text != "plain text" {
		t.Fatalf("text capture = %+v", l.clips)
	}
}

func TestClipboardImageCopyBack(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	l, _, _ := testLauncher(t)
	data := testPNG(t)
	item, ok := makeImageClip(data, nowForTest())
	if !ok {
		t.Fatal("image")
	}
	if err := saveClipImage(item, data); err != nil {
		t.Fatal(err)
	}
	var wrote []byte
	l.clipWriteImage = func(data []byte) error { wrote = append([]byte(nil), data...); return nil }
	l.copyClip(item)
	if len(wrote) != len(data) || string(wrote) != string(data) {
		t.Fatalf("copied %d bytes, want %d", len(wrote), len(data))
	}
}

func TestClipboardConfigLimits(t *testing.T) {
	cfg := &config{ClipboardMaxItems: 2, ClipboardMaxKB: 1}
	if got := clipboardMaxItems(cfg); got != 2 {
		t.Fatalf("max items = %d", got)
	}
	if got := clipboardMaxBytes(cfg); got != 1024 {
		t.Fatalf("max bytes = %d", got)
	}
	item, ok := makeClipItemLimit("this is more than one kilobyte of text", nil, nowForTest(), 8)
	if !ok || len(item.Text) > 24 {
		t.Fatalf("limited item = %+v", item)
	}
	var items []clipItem
	for _, text := range []string{"one", "two", "three"} {
		it, _ := makeClipItem(text, nil, nowForTest())
		items = addClipLimit(items, it, 2)
	}
	if len(items) != 2 || items[0].Text != "three" {
		t.Fatalf("limited clips = %+v", items)
	}
}

func TestSettingsClipboardTab(t *testing.T) {
	l, _, _ := testLauncher(t)
	tt := settingsTester(t, l)
	if err := tt.Click("Clipboard"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Maximum entries") || !tt.HasText("Maximum text size") {
		t.Fatalf("clipboard settings missing: %v", tt.Texts())
	}
}
