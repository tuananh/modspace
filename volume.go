package main

import (
	"errors"
	"fmt"
	"math"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

const volumeStepPercent = 5

// systemVolumeStatus reads the default sink's level and mute state, using
// the first mixer that answers: PipeWire's wpctl, PulseAudio's pactl,
// pamixer, or ALSA's amixer.
func systemVolumeStatus() (percent int, muted bool, err error) {
	if hasCommand("wpctl") {
		out, runErr := exec.Command("wpctl", "get-volume", "@DEFAULT_AUDIO_SINK@").Output()
		if runErr == nil {
			if percent, muted, err = parseWpctlVolume(string(out)); err == nil {
				return percent, muted, nil
			}
		}
	}
	if hasCommand("pactl") {
		out, runErr := exec.Command("pactl", "get-sink-volume", "@DEFAULT_SINK@").Output()
		mute, muteErr := exec.Command("pactl", "get-sink-mute", "@DEFAULT_SINK@").Output()
		if runErr == nil && muteErr == nil {
			if percent, muted, err = parsePactlVolume(string(out), string(mute)); err == nil {
				return percent, muted, nil
			}
		}
	}
	if hasCommand("pamixer") {
		out, runErr := exec.Command("pamixer", "--get-volume").Output()
		mute, muteErr := exec.Command("pamixer", "--get-mute").Output()
		if runErr == nil && muteErr == nil {
			if percent, muted, err = parsePamixerVolume(string(out), string(mute)); err == nil {
				return percent, muted, nil
			}
		}
	}
	if hasCommand("amixer") {
		out, runErr := exec.Command("amixer", "-D", "pulse", "get", "Master").Output()
		if runErr != nil {
			out, runErr = exec.Command("amixer", "get", "Master").Output()
		}
		if runErr == nil {
			if percent, muted, err = parseAmixerVolume(string(out)); err == nil {
				return percent, muted, nil
			}
		}
	}
	return 0, false, errors.New("no audio mixer found (wpctl, pactl, pamixer or amixer)")
}

// setSystemVolume sets the default sink to percent.
func setSystemVolume(percent int) error {
	percent = clampVolume(percent)
	commands := make([][]string, 0, 5)
	if hasCommand("wpctl") {
		commands = append(commands, []string{"wpctl", "set-volume", "@DEFAULT_AUDIO_SINK@", fmt.Sprintf("%d%%", percent)})
	}
	if hasCommand("pactl") {
		commands = append(commands, []string{"pactl", "set-sink-volume", "@DEFAULT_SINK@", fmt.Sprintf("%d%%", percent)})
	}
	if hasCommand("pamixer") {
		commands = append(commands, []string{"pamixer", "--set-volume", strconv.Itoa(percent)})
	}
	if hasCommand("amixer") {
		commands = append(commands, []string{"amixer", "-D", "pulse", "sset", "Master", fmt.Sprintf("%d%%", percent)})
		commands = append(commands, []string{"amixer", "sset", "Master", fmt.Sprintf("%d%%", percent)})
	}
	return runFirstAudio(commands, "set the volume")
}

// stepSystemVolume moves the sink by delta percent and returns the new level.
func stepSystemVolume(delta int) (int, error) {
	current, _, err := systemVolumeStatus()
	if err != nil {
		return 0, err
	}
	next := clampVolume(current + delta)
	if next == current {
		return current, nil
	}
	if err := setSystemVolume(next); err != nil {
		return 0, err
	}
	return next, nil
}

// toggleSystemMute toggles the default sink's mute state.
func toggleSystemMute() error {
	commands := make([][]string, 0, 5)
	if hasCommand("wpctl") {
		commands = append(commands, []string{"wpctl", "set-mute", "@DEFAULT_AUDIO_SINK@", "toggle"})
	}
	if hasCommand("pactl") {
		commands = append(commands, []string{"pactl", "set-sink-mute", "@DEFAULT_SINK@", "toggle"})
	}
	if hasCommand("pamixer") {
		commands = append(commands, []string{"pamixer", "--toggle-mute"})
	}
	if hasCommand("amixer") {
		commands = append(commands, []string{"amixer", "-D", "pulse", "sset", "Master", "toggle"})
		commands = append(commands, []string{"amixer", "sset", "Master", "toggle"})
	}
	return runFirstAudio(commands, "toggle mute")
}

func runFirstAudio(commands [][]string, action string) error {
	if len(commands) == 0 {
		return fmt.Errorf("no audio mixer found to %s", action)
	}
	var last error
	for _, command := range commands {
		if err := runAudio(command...); err != nil {
			last = err
			continue
		}
		return nil
	}
	return last
}

func runAudio(args ...string) error {
	if len(args) == 0 {
		return errors.New("empty audio command")
	}
	out, err := exec.Command(args[0], args[1:]...).CombinedOutput()
	if err != nil {
		detail := strings.TrimSpace(string(out))
		if detail == "" {
			return fmt.Errorf("%s: %w", args[0], err)
		}
		return fmt.Errorf("%s: %w: %s", args[0], err, detail)
	}
	return nil
}

func hasCommand(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func clampVolume(percent int) int {
	if percent < 0 {
		return 0
	}
	if percent > 100 {
		return 100
	}
	return percent
}

// parseVolumePercent accepts "42", "42%" and surrounding spaces.
func parseVolumePercent(text string) (int, error) {
	text = strings.TrimSpace(text)
	text = strings.TrimSpace(strings.TrimSuffix(text, "%"))
	percent, err := strconv.Atoi(text)
	if err != nil || percent < 0 || percent > 100 {
		return 0, errors.New("volume must be a number from 0 to 100")
	}
	return percent, nil
}

var percentPattern = regexp.MustCompile(`([0-9]{1,3})%`)

func parseWpctlVolume(out string) (int, bool, error) {
	fields := strings.Fields(out)
	for _, field := range fields {
		if !strings.HasSuffix(field, "%") {
			continue
		}
		percent, err := strconv.Atoi(strings.TrimSuffix(field, "%"))
		if err != nil {
			return 0, false, err
		}
		return clampVolume(percent), strings.Contains(out, "[MUTED]"), nil
	}
	if len(fields) < 2 {
		return 0, false, fmt.Errorf("unexpected wpctl output %q", strings.TrimSpace(out))
	}
	level, err := strconv.ParseFloat(fields[1], 64)
	if err != nil {
		return 0, false, fmt.Errorf("unexpected wpctl level %q", fields[1])
	}
	return clampVolume(int(math.Round(level * 100))), strings.Contains(out, "[MUTED]"), nil
}

func parsePactlVolume(out, mute string) (int, bool, error) {
	match := percentPattern.FindStringSubmatch(out)
	if len(match) < 2 {
		return 0, false, fmt.Errorf("unexpected pactl output %q", strings.TrimSpace(out))
	}
	percent, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false, err
	}
	return clampVolume(percent), strings.Contains(strings.ToLower(mute), "yes"), nil
}

func parsePamixerVolume(out, mute string) (int, bool, error) {
	percent, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 0, false, fmt.Errorf("unexpected pamixer output %q", strings.TrimSpace(out))
	}
	return clampVolume(percent), strings.Contains(strings.ToLower(mute), "true"), nil
}

func parseAmixerVolume(out string) (int, bool, error) {
	match := percentPattern.FindStringSubmatch(out)
	if len(match) < 2 {
		return 0, false, fmt.Errorf("unexpected amixer output %q", strings.TrimSpace(out))
	}
	percent, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false, err
	}
	return clampVolume(percent), strings.Contains(out, "[off]"), nil
}
