//go:build linux && (amd64 || arm64)

package main

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var iconThemeOnce sync.Once
var iconThemeLookup func() string

// iconThemeName returns the GTK icon theme the display currently uses. It
// is empty before GTK has a display, and where the calls are unavailable.
func iconThemeName() string {
	iconThemeOnce.Do(func() {
		gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		var displayDefault func() uintptr
		var themeForDisplay func(uintptr) uintptr
		var themeName func(uintptr) *byte
		bind := func(fn any, name string) bool {
			sym, err := purego.Dlsym(gtk, name)
			if err != nil || sym == 0 {
				return false
			}
			purego.RegisterFunc(fn, sym)
			return true
		}
		if !bind(&displayDefault, "gdk_display_get_default") ||
			!bind(&themeForDisplay, "gtk_icon_theme_get_for_display") ||
			!bind(&themeName, "gtk_icon_theme_get_theme_name") {
			return
		}
		iconThemeLookup = func() string {
			display := displayDefault()
			if display == 0 {
				return ""
			}
			theme := themeForDisplay(display)
			if theme == 0 {
				return ""
			}
			return cString(themeName(theme))
		}
	})
	if iconThemeLookup == nil {
		return ""
	}
	return iconThemeLookup()
}

func cString(p *byte) string {
	if p == nil {
		return ""
	}
	var out []byte
	for i := 0; ; i++ {
		c := *(*byte)(unsafe.Add(unsafe.Pointer(p), i))
		if c == 0 {
			break
		}
		out = append(out, c)
	}
	return string(out)
}
