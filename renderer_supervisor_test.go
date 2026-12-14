package main

import (
	"strings"
	"testing"
	"time"
)

func TestRendererSupervisionWanted(t *testing.T) {
	noEnv := func(string) string { return "" }
	if !rendererSupervisionWanted(defaultConfig(), noEnv) {
		t.Error("default config: GPU renderer not supervised")
	}
	for _, tc := range []struct {
		name string
		cpu  bool
		env  map[string]string
	}{
		{"cpu renderer", true, nil},
		{"MYGO_GPU=0", false, map[string]string{"MYGO_GPU": "0"}},
		{"user's GSK_RENDERER", false, map[string]string{"GSK_RENDERER": "ngl"}},
		{"user's GDK_DISABLE", false, map[string]string{"GDK_DISABLE": "gl"}},
		{"user's GDK_DEBUG", false, map[string]string{"GDK_DEBUG": "gl-disable"}},
		{"supervised child", false, map[string]string{rendererChildMarker: "1"}},
	} {
		cfg := defaultConfig()
		if tc.cpu {
			cfg.Renderer = rendererCPU
		}
		if rendererSupervisionWanted(cfg, func(k string) string { return tc.env[k] }) {
			t.Errorf("%s: supervised", tc.name)
		}
	}
}

func TestRendererChildEnv(t *testing.T) {
	got := rendererChildEnv([]string{
		"MYGO_GPU=1",
		"HOME=/home/x",
		rendererChildMarker + "=old",
	}, true, 3)
	env := map[string]string{}
	for _, kv := range got {
		k, v, _ := strings.Cut(kv, "=")
		if _, dup := env[k]; dup {
			t.Errorf("%s set twice", k)
		}
		env[k] = v
	}
	for k, want := range map[string]string{
		"MYGO_GPU":             "0",
		"HOME":                 "/home/x",
		rendererChildMarker:    "1",
		rendererReadyFD:        "3",
		rendererFallbackMarker: "1",
	} {
		if env[k] != want {
			t.Errorf("%s = %q, want %q", k, env[k], want)
		}
	}
	// The GPU attempt keeps the parent's MYGO_GPU and sets no fallback.
	probe := rendererChildEnv([]string{"MYGO_GPU=1"}, false, 4)
	if !strings.Contains(strings.Join(probe, " "), "MYGO_GPU=1") {
		t.Errorf("GPU child env = %v", probe)
	}
	if strings.Contains(strings.Join(probe, " "), rendererFallbackMarker) {
		t.Errorf("GPU child got a fallback marker: %v", probe)
	}
}

func TestSplitNulArgs(t *testing.T) {
	got := splitNulArgs([]byte("modspace\x00--mygo-opened-at-login\x00--view\x00emoji\x00"))
	want := []string{"modspace", "--mygo-opened-at-login", "--view", "emoji"}
	if len(got) != len(want) {
		t.Fatalf("splitNulArgs = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("splitNulArgs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRendererChildReady(t *testing.T) {
	status, ready, err := runRendererChild("/bin/sh", []string{"-c", "printf x >&3"}, false, time.Second)
	if err != nil || status != 0 || !ready {
		t.Fatalf("status %d, ready %v, err %v; want 0, true, nil", status, ready, err)
	}
}

func TestRendererChildFailure(t *testing.T) {
	status, ready, err := runRendererChild("/bin/sh", []string{"-c", "exit 3"}, false, time.Second)
	if err != nil || status != 3 || ready {
		t.Fatalf("status %d, ready %v, err %v; want 3, false, nil", status, ready, err)
	}
}

func TestRendererChildTimeout(t *testing.T) {
	status, ready, err := runRendererChild("/bin/sh", []string{"-c", "sleep 5"}, false, 50*time.Millisecond)
	if err != nil || ready || status == 0 {
		t.Fatalf("status %d, ready %v, err %v; want killed without ready", status, ready, err)
	}
}
