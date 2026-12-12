package main

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

//go:embed emoji/emoji.json
var emojiJSON []byte

// emojiItem is one fully-qualified emoji: its character, English name,
// CLDR keywords and Unicode group.
type emojiItem struct {
	Char     string   `json:"c"`
	Name     string   `json:"n"`
	Keywords []string `json:"k"`
	Category string   `json:"g"`
	Subgroup string   `json:"s"`
	// Tones holds the light, medium-light, medium, medium-dark and dark
	// variants of the emoji, empty where it has none.
	Tones []string `json:"t,omitempty"`
}

var emojiTones = []struct {
	id    string
	label string
}{
	{"default", "Default"},
	{"light", "Light"},
	{"medium-light", "Medium light"},
	{"medium", "Medium"},
	{"medium-dark", "Medium dark"},
	{"dark", "Dark"},
}

func normalizeEmojiTone(id string) string {
	for _, tone := range emojiTones {
		if tone.id == id {
			return id
		}
	}
	return "default"
}

func emojiToneLabel(id string) string {
	id = normalizeEmojiTone(id)
	for _, tone := range emojiTones {
		if tone.id == id {
			return tone.label
		}
	}
	return "Default"
}

func emojiToneTitle(id string) string {
	return emojiToneLabel(id) + " skin tone"
}

// emojiToneSwatch is a hand in the tone, so the control shows the color as
// well as its name.
func emojiToneSwatch(id string) string {
	if i := emojiToneIndex(id); i >= 0 {
		return "✋" + string(rune(0x1F3FB+i))
	}
	return "✋"
}

func emojiToneIndex(id string) int {
	switch normalizeEmojiTone(id) {
	case "light":
		return 0
	case "medium-light":
		return 1
	case "medium":
		return 2
	case "medium-dark":
		return 3
	case "dark":
		return 4
	}
	return -1
}

// display returns the emoji in tone, or its default presentation.
func (e emojiItem) display(tone string) string {
	i := emojiToneIndex(tone)
	if i >= 0 && i < len(e.Tones) && e.Tones[i] != "" {
		return e.Tones[i]
	}
	return e.Char
}

var emojiCategories = []struct {
	id    string
	label string
}{
	{"all", "All categories"},
	{"pinned", "Pinned"},
	{"smileys", "Smileys"},
	{"people", "People"},
	{"nature", "Nature"},
	{"food", "Food"},
	{"travel", "Travel"},
	{"activities", "Activities"},
	{"objects", "Objects"},
	{"symbols", "Symbols"},
	{"flags", "Flags"},
}

const (
	emojiColumns     = 12
	emojiRenderLimit = 240
	emojiQueryLimit  = 80
	emojiRecentLimit = 12
)

var (
	emojiOnce  sync.Once
	emojiAll   []emojiItem
	emojiByKey map[string]emojiItem
)

func loadEmoji() []emojiItem {
	emojiOnce.Do(func() {
		if err := json.Unmarshal(emojiJSON, &emojiAll); err != nil {
			logf("loading emoji: %v", err)
			return
		}
		emojiByKey = make(map[string]emojiItem, len(emojiAll))
		for _, item := range emojiAll {
			emojiByKey[item.Char] = item
		}
		sort.SliceStable(emojiAll, func(i, j int) bool {
			return emojiCategoryOrder(emojiAll[i].Category) < emojiCategoryOrder(emojiAll[j].Category)
		})
	})
	return emojiAll
}

func emojiCategoryOrder(id string) int {
	for i, cat := range emojiCategories {
		if cat.id == id {
			return i
		}
	}
	return len(emojiCategories)
}

func emojiCategoryLabel(id string) string {
	for _, cat := range emojiCategories {
		if cat.id == id {
			return cat.label
		}
	}
	return "Emoji"
}

func normalizeEmojiCategory(id string) string {
	for _, cat := range emojiCategories {
		if cat.id == id {
			return id
		}
	}
	return "all"
}

// emojiResults are the visible emoji for one query and category. Pinned
// matches stay first; the rest are ranked by the same matcher as apps.
type emojiResults struct {
	recent    []emojiItem
	pinned    []emojiItem
	rest      []emojiItem
	total     int
	truncated bool
}

func searchEmoji(query, category string, pins []string) emojiResults {
	return searchEmojiRecents(query, category, pins, nil)
}

func searchEmojiRecents(query, category string, pins, recents []string) emojiResults {
	category = normalizeEmojiCategory(category)
	items := loadEmoji()
	q := fold(query)
	pinnedSet := make(map[string]bool, len(pins))
	for _, pin := range pins {
		pinnedSet[pin] = true
	}

	var recent []emojiItem
	recentSet := map[string]bool{}
	if q == "" && category == "all" {
		for _, char := range recents {
			if len(recent) >= emojiRecentLimit {
				break
			}
			item, ok := emojiByKey[char]
			if !ok || recentSet[char] {
				continue
			}
			recentSet[char] = true
			recent = append(recent, item)
		}
	}

	inCategory := func(item emojiItem) bool {
		switch category {
		case "all":
			return true
		case "pinned":
			return pinnedSet[item.Char]
		default:
			return item.Category == category
		}
	}

	var pinned []emojiItem
	seenPinned := map[string]bool{}
	for _, pin := range pins {
		item, ok := emojiByKey[pin]
		if !ok || !inCategory(item) || seenPinned[pin] || recentSet[pin] {
			continue
		}
		if _, ok := matchEmoji(item, q); !ok {
			continue
		}
		seenPinned[pin] = true
		pinned = append(pinned, item)
	}

	type scored struct {
		item  emojiItem
		score int
		order int
	}
	var matches []scored
	for i, item := range items {
		if !inCategory(item) || seenPinned[item.Char] || recentSet[item.Char] {
			continue
		}
		score, ok := matchEmoji(item, q)
		if !ok {
			continue
		}
		matches = append(matches, scored{item: item, score: score, order: i})
	}
	sort.SliceStable(matches, func(i, j int) bool {
		if q != "" && matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return matches[i].order < matches[j].order
	})
	total := len(pinned) + len(matches)
	limit := emojiRenderLimit
	if q != "" {
		limit = emojiQueryLimit
	}
	if limit < 1 {
		limit = 1
	}
	truncated := len(matches) > limit
	if truncated {
		matches = matches[:limit]
	}
	rest := make([]emojiItem, len(matches))
	for i := range matches {
		rest[i] = matches[i].item
	}
	return emojiResults{recent: recent, pinned: pinned, rest: rest, total: total, truncated: truncated}
}

func matchEmoji(item emojiItem, q string) (int, bool) {
	if q == "" {
		return 0, true
	}
	keywords := make([]string, 0, len(item.Keywords)+3)
	keywords = append(keywords, item.Keywords...)
	keywords = append(keywords, emojiCategoryLabel(item.Category), strings.ReplaceAll(item.Subgroup, "-", " "))
	return matchEntry(entry{name: item.Name, subtitle: emojiCategoryLabel(item.Category), keywords: keywords}, q)
}

func emojiFor(char string) (emojiItem, bool) {
	loadEmoji()
	item, ok := emojiByKey[char]
	return item, ok
}

// addRecentEmoji moves char to the front and keeps the newest 12.
func addRecentEmoji(recents []string, char string) []string {
	if char == "" {
		return recents
	}
	out := make([]string, 0, min(len(recents)+1, emojiRecentLimit))
	out = append(out, char)
	for _, existing := range recents {
		if existing == char {
			continue
		}
		out = append(out, existing)
		if len(out) == emojiRecentLimit {
			break
		}
	}
	return out
}

func emojiResultsEqual(a, b emojiResults) bool {
	if a.total != b.total || a.truncated != b.truncated ||
		len(a.recent) != len(b.recent) || len(a.pinned) != len(b.pinned) || len(a.rest) != len(b.rest) {
		return false
	}
	for i := range a.recent {
		if a.recent[i].Char != b.recent[i].Char {
			return false
		}
	}
	for i := range a.pinned {
		if a.pinned[i].Char != b.pinned[i].Char {
			return false
		}
	}
	for i := range a.rest {
		if a.rest[i].Char != b.rest[i].Char {
			return false
		}
	}
	return true
}
