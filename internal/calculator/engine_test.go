package calculator

import "testing"

func TestEvaluateLine(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"2+2", "4"},
		{"(2+3)*4", "20"},
		{"20% of 150", "30"},
		{"10 km in miles", "6.214 miles"},
		{"150 minutes in hours", "2.5 hours"},
		{"sqrt(144)", "12"},
	}
	for _, tc := range cases {
		got, err := NewEngine().EvaluateLine(tc.input)
		if err != nil {
			t.Errorf("%q: %v", tc.input, err)
			continue
		}
		if got != tc.want {
			t.Errorf("%q = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestEvaluateLineError(t *testing.T) {
	if _, err := NewEngine().EvaluateLine("2 +"); err == nil {
		t.Fatal("expected an error for an incomplete expression")
	}
}
