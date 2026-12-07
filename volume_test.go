package main

import "testing"

func TestParseVolumePercent(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int
		ok   bool
	}{
		{"42", 42, true},
		{"42%", 42, true},
		{" 0 % ", 0, true},
		{"100", 100, true},
		{"-1", 0, false},
		{"101", 0, false},
		{"loud", 0, false},
		{"", 0, false},
	} {
		got, err := parseVolumePercent(tc.in)
		if (err == nil) != tc.ok || (tc.ok && got != tc.want) {
			t.Errorf("parseVolumePercent(%q) = %d, %v", tc.in, got, err)
		}
	}
}

func TestParseMixerVolume(t *testing.T) {
	if percent, muted, err := parseWpctlVolume("Volume: 0.33"); err != nil || percent != 33 || muted {
		t.Errorf("wpctl = %d, %v, %v", percent, muted, err)
	}
	if percent, muted, err := parseWpctlVolume("Volume: 0.42 [MUTED]"); err != nil || percent != 42 || !muted {
		t.Errorf("wpctl muted = %d, %v, %v", percent, muted, err)
	}
	pactl := "Volume: front-left: 21345 /  33% / -29.23 dB, front-right: 21345 / 33%"
	if percent, muted, err := parsePactlVolume(pactl, "Mute: no"); err != nil || percent != 33 || muted {
		t.Errorf("pactl = %d, %v, %v", percent, muted, err)
	}
	if percent, muted, err := parsePactlVolume(pactl, "Mute: yes"); err != nil || percent != 33 || !muted {
		t.Errorf("pactl muted = %d, %v, %v", percent, muted, err)
	}
	if percent, muted, err := parsePamixerVolume("42\n", "true\n"); err != nil || percent != 42 || !muted {
		t.Errorf("pamixer = %d, %v, %v", percent, muted, err)
	}
	amixer := "Front Left: Playback 21345 [33%] [-29.23dB] [off]"
	if percent, muted, err := parseAmixerVolume(amixer); err != nil || percent != 33 || !muted {
		t.Errorf("amixer = %d, %v, %v", percent, muted, err)
	}
}
