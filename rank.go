package main

import (
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// fold normalizes text for matching: lower case, composed, with the width
// and the accents of Latin letters removed, as every field and query is
// folded once. "Café" and "ＣＡＦＥ" both become "cafe".
func fold(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	var b strings.Builder
	b.Grow(len(s))
	// NFC first, then NFD so combining marks can be dropped, then case
	// folding through ToLower.
	s = norm.NFC.String(s)
	s = norm.NFD.String(s)
	for _, r := range s {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		// Full-width ASCII forms become their ASCII letters, width-insensitively.
		if r >= 0xFF01 && r <= 0xFF5E {
			r -= 0xFEE0
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// isSeparator is where a word starts in a name: the usual separators, plus
// the punctuation a desktop entry tends to have.
func isSeparator(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '-', '.', '/', '(', ')', '[', ']', ',', ':', '_', '+', '&':
		return true
	}
	return false
}

// initials returns the first letter of every word of a folded name.
func initials(name string) string {
	var b strings.Builder
	start := true
	for _, r := range name {
		if isSeparator(r) {
			start = true
			continue
		}
		if start && unicode.IsLetter(r) || start && unicode.IsDigit(r) {
			b.WriteRune(r)
			start = false
		}
	}
	return b.String()
}

// scoreField scores how well q, already folded, matches text. It returns
// false when the characters do not align at all. The scores are in the
// The scores are shaped so an exact name beats a prefix, a prefix beats
// a word start, that beats a run inside a word, and the loosest is a
// subsequence such as "vsc" for Visual Studio Code.
func scoreField(text, q string, allowSubsequence bool) (int, bool) {
	if q == "" {
		return 0, true
	}
	n := fold(text)
	if n == "" {
		return 0, false
	}
	if n == q {
		return 1000, true
	}
	if strings.HasPrefix(n, q) {
		return 920 - min(len(n)-len(q), 80), true
	}
	// A word start, earlier words ranking higher.
	wordIndex := 0
	start := 0
	for i, r := range n {
		if isSeparator(r) {
			start = i + 1
			wordIndex++
			continue
		}
		if start == i && strings.HasPrefix(n[i:], q) {
			return 860 - min(wordIndex*8, 60) - min(len(n)-len(q), 40), true
		}
	}
	// Initials, with or without later words: "vsc" and "gimp".
	ini := initials(n)
	if strings.HasPrefix(ini, q) {
		return 830 - min(len(ini)-len(q), 40), true
	}
	if i := strings.Index(n, q); i >= 0 {
		return 700 - min(i, 120), true
	}
	if allowSubsequence {
		if s, ok := subsequenceScore(n, q); ok {
			return s, true
		}
	}
	return 0, false
}

// subsequenceScore scores q's characters found in order in n, rewarding
// runs and word starts and charging for gaps.
func subsequenceScore(n, q string) (int, bool) {
	score := 420
	gaps := 0
	pos := 0
	prev := -2
	first := true
	for _, want := range q {
		found := false
		for i := pos; i < len(n); {
			r, size := utf8.DecodeRuneInString(n[i:])
			if r == want {
				if i == prev+1 {
					score += 12
				} else if i > 0 {
					prevRune, _ := utf8.DecodeLastRuneInString(n[:i])
					if isSeparator(prevRune) {
						score += 6
					}
				}
				if first {
					first = false
					if i == 0 {
						score += 12
					} else {
						prevRune, _ := utf8.DecodeLastRuneInString(n[:i])
						if isSeparator(prevRune) {
							score += 8
						}
					}
				}
				if prev >= 0 && i-prev > 1 {
					gap := i - prev - 1
					gaps += gap
					score -= min(gap*6, 24)
				}
				prev = i
				pos = i + size
				found = true
				break
			}
			i += size
		}
		if !found {
			return 0, false
		}
	}
	// A subsequence spread across a phrase matches almost anything ("code"
	// inside "com uploadedlobster peek"), which no launcher should suggest.
	// Keep it for near-initials and small typos only.
	if gaps > len(q)-1 {
		return 0, false
	}
	return max(score, 60), true
}

// matchEntry scores an entry against a folded query. A name hit counts
// most; a keyword or subtitle hit still finds the row but ranks below a
// name.
func matchEntry(e entry, q string) (int, bool) {
	nameScore, ok := scoreField(e.name, q, true)
	if ok {
		return nameScore, true
	}
	best := 0
	found := false
	for _, keyword := range e.keywords {
		if s, ok := scoreField(keyword, q, false); ok {
			if s*85/100 > best {
				best = s * 85 / 100
				found = true
			}
		}
	}
	if s, ok := scoreField(e.subtitle, q, false); ok {
		if s*60/100 > best {
			best = s * 60 / 100
			found = true
		}
	}
	return best, found
}

// rankedEntry is a match with its final score.
type rankedEntry struct {
	entry entry
	score int
}

// rank returns the entries matching query, best first, with frecency and
// kind breaking ties. An empty query lists everything by frecency.
func rank(entries []entry, query string, cfg *config, now time.Time) []entry {
	q := fold(query)
	type scored struct {
		e     entry
		score int
	}
	var found []scored
	for _, e := range entries {
		if q == "" {
			found = append(found, scored{e, 0})
			continue
		}
		s, ok := matchEntry(e, q)
		if !ok {
			continue
		}
		// Frecency is a nudge, not an override: a used app climbs over a
		// slightly better text match, but not over an exact name.
		nudge := int(cfg.frecency(e.id, now) * 22)
		nudge = min(nudge, 260)
		if nudge > 0 {
			s += nudge
		}
		if e.kind == kindApp {
			s += 4
		}
		found = append(found, scored{e, s})
	}
	sort.SliceStable(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if q == "" {
			fa, fb := cfg.frecency(a.e.id, now), cfg.frecency(b.e.id, now)
			if fa != fb {
				return fa > fb
			}
			return lessName(a.e, b.e)
		}
		if a.score != b.score {
			return a.score > b.score
		}
		fa, fb := cfg.frecency(a.e.id, now), cfg.frecency(b.e.id, now)
		if fa != fb {
			return fa > fb
		}
		return lessName(a.e, b.e)
	})
	out := make([]entry, len(found))
	for i := range found {
		out[i] = found[i].e
	}
	return out
}

func lessName(a, b entry) bool {
	an, bn := fold(a.name), fold(b.name)
	if an != bn {
		return an < bn
	}
	if a.kind != b.kind {
		return a.kind < b.kind
	}
	return a.id < b.id
}

// byFrecency sorts a copy of entries by their frecency, then by name.
func byFrecency(entries []entry, cfg *config, now time.Time) []entry {
	out := append([]entry(nil), entries...)
	sort.SliceStable(out, func(i, j int) bool {
		fi, fj := cfg.frecency(out[i].id, now), cfg.frecency(out[j].id, now)
		if fi != fj {
			return fi > fj
		}
		return lessName(out[i], out[j])
	})
	return out
}

var hostPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}(?::\d+)?(?:/\S*)?$`)

// detectURL reports a URL the query itself asks to open: a pasted address,
// or a bare host such as github.com.
func detectURL(query string) (string, bool) {
	q := strings.TrimSpace(query)
	if q == "" || strings.ContainsAny(q, " \t\n") {
		return "", false
	}
	if strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") {
		if u, err := url.Parse(q); err == nil && u.Host != "" {
			return q, true
		}
		return "", false
	}
	if strings.Contains(q, "://") {
		return "", false
	}
	lower := strings.ToLower(q)
	if hostPattern.MatchString(lower) {
		return "https://" + q, true
	}
	return "", false
}

// webSearchURL asks the user's search engine for query.
func webSearchURL(query string) string {
	return "https://duckduckgo.com/?q=" + url.QueryEscape(strings.TrimSpace(query))
}
