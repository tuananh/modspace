//go:build linux && (amd64 || arm64)

package main

import (
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
)

func TestSetProgramName(t *testing.T) {
	glib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Skipf("glib is not available: %v", err)
	}
	sym, err := purego.Dlsym(glib, "g_get_prgname")
	if err != nil || sym == 0 {
		t.Skip("g_get_prgname is not available")
	}
	var getPrgname func() *byte
	purego.RegisterFunc(&getPrgname, sym)
	setProgramName("modspace")
	p := getPrgname()
	if p == nil {
		t.Fatal("g_get_prgname returned nil after setProgramName")
	}
	if got := testCString(p); got != "modspace" {
		t.Fatalf("g_get_prgname = %q, want modspace", got)
	}
}

func testCString(p *byte) string {
	var b []byte
	for i := 0; ; i++ {
		c := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if c == 0 {
			return string(b)
		}
		b = append(b, c)
	}
}
