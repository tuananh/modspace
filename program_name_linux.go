//go:build linux && (amd64 || arm64)

package main

import (
	"syscall"

	"github.com/ebitengine/purego"
)

// setProgramName names the process for GLib before GTK starts. mygo names
// the program after the executable when the app has not, and GTK takes the
// class of its windows (WM_CLASS) and its app id from the program name. A
// build left under another name, or a copy made to run beside the installed
// one, would otherwise stop matching the desktop entry's StartupWMClass and
// any window rule written for modspace. Naming the program here keeps them
// for every name the executable has.
func setProgramName(name string) {
	glib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	sym, err := purego.Dlsym(glib, "g_set_prgname")
	if err != nil || sym == 0 {
		return
	}
	var setPrgname func(*byte)
	purego.RegisterFunc(&setPrgname, sym)
	ptr, err := syscall.BytePtrFromString(name)
	if err != nil {
		return
	}
	setPrgname(ptr)
}
