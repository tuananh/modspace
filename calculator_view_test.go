package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCalculatorEvaluation(t *testing.T) {
	l, _, tt := testLauncher(t)
	cases := []struct {
		input string
		want  string
	}{
		{"2+2", "4"},
		{"20% of 150", "30"},
		{"10 km in miles", "6.214 miles"},
		{"2h30m in minutes", "150 minutes"},
	}
	for _, tc := range cases {
		l.query.Set(tc.input)
		tt.Frame()
		if got := l.calcInline.Peek(); got.Result != tc.want {
			t.Errorf("%q = %+v, want result %q", tc.input, got, tc.want)
		}
	}
}

func TestInlineCalculatorCard(t *testing.T) {
	l, _, tt := testLauncher(t)
	var copied string
	l.clipWriteText = func(text string) { copied = text }
	l.query.Set("250 usd in eur")
	tt.Frame()

	got := l.calcInline.Peek()
	if got.Result == "" {
		t.Fatalf("no inline result: %+v", got)
	}
	if !tt.HasText("Calculator") || !tt.HasText("US Dollar") || !tt.HasText("Euro") {
		t.Fatalf("inline card not rendered: %v", tt.Texts())
	}
	if tt.HasText("Quick Web") {
		t.Errorf("Quick Web should be hidden for calculator results: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if copied != got.Result {
		t.Fatalf("copied %q, want %q", copied, got.Result)
	}
}
