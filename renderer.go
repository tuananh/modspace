package main

import (
	"os"
	"strings"
)

const (
	rendererGPU = "gpu"
	rendererCPU = "cpu"
)

var rendererModes = []struct {
	id          string
	label       string
	description string
}{
	{rendererGPU, "GPU", "GPU (default)"},
	{rendererCPU, "CPU", "CPU (lower memory)"},
}

func parseRenderer(value string) string {
	if strings.EqualFold(strings.TrimSpace(value), rendererCPU) {
		return rendererCPU
	}
	return rendererGPU
}

func rendererLabel(mode string) string {
	if parseRenderer(mode) == rendererCPU {
		return "CPU"
	}
	return "GPU"
}

// applyRenderer selects MyGo's renderer before the application starts GTK.
// CPU rendering avoids Mesa's Vulkan/LLVM stack; GPU stays the default.
func applyRenderer(mode string) {
	switch parseRenderer(mode) {
	case rendererCPU:
		_ = os.Setenv("MYGO_GPU", "0")
	case rendererGPU:
		if os.Getenv("MYGO_GPU") == "0" {
			_ = os.Unsetenv("MYGO_GPU")
		}
	}
}
