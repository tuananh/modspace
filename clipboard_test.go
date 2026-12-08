package main

import (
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
