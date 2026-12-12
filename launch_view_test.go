package main

import "testing"

func TestParseLaunchView(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--view", "emoji"}, "emoji"},
		{[]string{"--view=emoji"}, "emoji"},
		{[]string{"--view", "clipboard"}, "clipboard"},
		{[]string{"--view=settings"}, "settings"},
		{[]string{"--view", "nope"}, ""},
		{nil, ""},
	} {
		if got := parseLaunchView(tc.args); got != tc.want {
			t.Errorf("parseLaunchView(%v) = %q, want %q", tc.args, got, tc.want)
		}
	}
}

func TestBarePositionalsAreNotViews(t *testing.T) {
	for _, args := range [][]string{{"emoji"}, {"clipboard"}, {"settings"}} {
		if got := parseLaunchView(args); got != "" {
			t.Errorf("parseLaunchView(%v) = %q, want empty", args, got)
		}
	}
}

func TestParseLaunchToggle(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"--toggle"}, true},
		{[]string{"-t"}, true},
		{[]string{"--view", "emoji", "--toggle"}, true},
		{[]string{"--view", "emoji"}, false},
		{nil, false},
	} {
		if got := parseLaunchToggle(tc.args); got != tc.want {
			t.Errorf("parseLaunchToggle(%v) = %v, want %v", tc.args, got, tc.want)
		}
	}
}
