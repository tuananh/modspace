package main

import (
	"os"
	"testing"
)

func TestRendererModes(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", rendererGPU},
		{"gpu", rendererGPU},
		{"GPU", rendererGPU},
		{"cpu", rendererCPU},
		{" CPU ", rendererCPU},
	} {
		if got := parseRenderer(tc.in); got != tc.want {
			t.Errorf("parseRenderer(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestApplyRenderer(t *testing.T) {
	t.Setenv("MYGO_GPU", "1")
	applyRenderer("cpu")
	if got := os.Getenv("MYGO_GPU"); got != "0" {
		t.Fatalf("CPU renderer set MYGO_GPU=%q", got)
	}
	applyRenderer("gpu")
	if _, ok := os.LookupEnv("MYGO_GPU"); ok {
		t.Fatalf("GPU renderer left MYGO_GPU=%q", os.Getenv("MYGO_GPU"))
	}
}
