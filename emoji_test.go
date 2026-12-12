package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEmojiData(t *testing.T) {
	items := loadEmoji()
	if len(items) < 1500 {
		t.Fatalf("only %d emoji", len(items))
	}
	seen := map[string]bool{}
	for _, item := range items {
		if item.Char == "" || item.Name == "" {
			t.Fatalf("empty emoji: %+v", item)
		}
		if seen[item.Char] {
			t.Fatalf("duplicate emoji %q", item.Char)
		}
		seen[item.Char] = true
		if normalizeEmojiCategory(item.Category) != item.Category {
			t.Fatalf("unknown category %q", item.Category)
		}
		for _, r := range item.Char {
			if r >= 0x1F3FB && r <= 0x1F3FF {
				t.Fatalf("skin tone in default set: %q", item.Char)
			}
		}
	}
}

func TestEmojiSearchCategoriesAndPins(t *testing.T) {
	all := searchEmoji("", "all", nil)
	if all.total == 0 || len(all.pinned) != 0 {
		t.Fatalf("all results: %+v", all)
	}
	food := searchEmoji("", "food", nil)
	if len(food.rest) == 0 {
		t.Fatal("no food")
	}
	for _, item := range food.rest {
		if item.Category != "food" {
			t.Fatalf("food category contains %q (%s)", item.Char, item.Category)
		}
	}
	pinned := searchEmoji("", "all", []string{"😀"})
	if len(pinned.pinned) != 1 || pinned.pinned[0].Char != "😀" || pinned.rest[0].Char == "😀" {
		t.Fatalf("pinned results: %+v", pinned)
	}
	if got := searchEmoji("", "pinned", []string{"😀"}); len(got.pinned) != 1 || len(got.rest) != 0 {
		t.Fatalf("pinned category: %+v", got)
	}
	grin := searchEmoji("grinning", "all", nil)
	if len(grin.rest) == 0 || !strings.Contains(strings.ToLower(grin.rest[0].Name), "grinning") {
		t.Fatalf("grinning search: %+v", grin.rest[:min(3, len(grin.rest))])
	}
	if got := searchEmoji("zzzzznope", "all", nil); len(got.pinned)+len(got.rest) != 0 {
		t.Fatalf("no-results search returned %+v", got)
	}
}

func TestToggleEmojiPin(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	l.emojiOpen.Set(true)
	l.emojiCategory.Set("all")
	l.emojiChosen.Set("😀")
	l.toggleEmojiPin()
	if len(cfg.PinnedEmoji) != 1 || cfg.PinnedEmoji[0] != "😀" {
		t.Fatalf("pins = %v", cfg.PinnedEmoji)
	}
	l.toggleEmojiPin()
	if len(cfg.PinnedEmoji) != 0 {
		t.Fatalf("pins after unpin = %v", cfg.PinnedEmoji)
	}
}

func TestEmojiView(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.openEmoji()
	tt.Frame()
	if !tt.HasText("All categories") || !tt.HasText("Default skin tone") {
		t.Fatalf("emoji view: %v", tt.Texts())
	}
	l.emojiHover.Set("😀")
	tt.Frame()
	if !tt.HasText("grinning face") {
		t.Fatalf("emoji hover name missing: %v", tt.Texts())
	}
	l.emojiHover.Set("")
	tt.Frame()
	if !tt.HasText("grinning face") {
		t.Fatalf("emoji grid did not render: %v", tt.Texts())
	}
}

func TestEmojiTones(t *testing.T) {
	item, ok := emojiFor("👍")
	if !ok {
		t.Fatal("thumbs up not found")
	}
	if got := item.display("default"); got != "👍" {
		t.Fatalf("default = %q", got)
	}
	dark := item.display("dark")
	if dark == "👍" || !strings.Contains(dark, "🏿") {
		t.Fatalf("dark variant = %q", dark)
	}
	for _, tc := range []struct{ id, label string }{
		{"default", "Default"},
		{"medium-light", "Medium light"},
		{"medium-dark", "Medium dark"},
	} {
		if got := emojiToneLabel(tc.id); got != tc.label {
			t.Fatalf("label(%q) = %q, want %q", tc.id, got, tc.label)
		}
	}
}

func TestEmojiToneDropdown(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.openEmoji()
	tt.Frame()
	if err := tt.Click("Skin tone"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Medium light") {
		t.Fatalf("tone options missing: %v", tt.Texts())
	}
	if err := tt.Click("Dark"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := l.emojiTone.Peek(); got != "dark" {
		t.Fatalf("tone = %q, want dark", got)
	}
}

func TestEmojiArrowNavigation(t *testing.T) {
	l, _, tt := testLauncher(t)
	l.openEmoji()
	tt.Frame()
	l.input.Focus()
	first := l.emojiChosen.Peek()
	tt.Key(0, ui.KeyRight)
	second := l.emojiChosen.Peek()
	if second == first {
		t.Fatalf("Right did not move: %q", second)
	}
	tt.Key(0, ui.KeyLeft)
	if got := l.emojiChosen.Peek(); got != first {
		t.Fatalf("Left returned to %q, want %q", got, first)
	}
}

func TestEmojiPinnedNavigation(t *testing.T) {
	l, cfg, _ := testLauncher(t)
	cfg.PinnedEmoji = []string{"😀"}
	l.emojiPinsRev.Update(func(n int) int { return n + 1 })
	l.openEmoji()
	if got := l.emojiChosen.Peek(); got != "😀" {
		t.Fatalf("pinned selection = %q", got)
	}
	l.moveEmoji(0, 1)
	res := l.emojiResults()
	if len(res.rest) == 0 {
		t.Fatal("no rest emoji")
	}
	if got := l.emojiChosen.Peek(); got != res.rest[0].Char {
		t.Fatalf("Down from pinned selected %q, want first rest %q", got, res.rest[0].Char)
	}
	l.moveEmoji(0, -1)
	if got := l.emojiChosen.Peek(); got != "😀" {
		t.Fatalf("Up from first rest selected %q, want pinned 😀", got)
	}
}

func TestRecentEmoji(t *testing.T) {
	got := []string{}
	for i := 0; i < 30; i++ {
		char := string(rune(0x1F600 + i))
		got = addRecentEmoji(got, char)
	}
	if len(got) != 12 {
		t.Fatalf("recent len = %d, want 12", len(got))
	}
	again := addRecentEmoji(got, got[10])
	if again[0] != got[10] || len(again) != 12 {
		t.Fatalf("dedupe/move = %v", again)
	}
}

func TestRecentEmojiSection(t *testing.T) {
	items := loadEmoji()
	if len(items) < 2 {
		t.Fatal("emoji data missing")
	}
	a, b := items[0].Char, items[1].Char
	res := searchEmojiRecents("", "all", nil, []string{a, b})
	if len(res.recent) != 2 || res.recent[0].Char != a {
		t.Fatalf("recent = %v", res.recent)
	}
	for _, item := range res.rest {
		if item.Char == a || item.Char == b {
			t.Fatalf("recent %q leaked into rest", item.Char)
		}
	}
}
