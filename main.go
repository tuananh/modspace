// modspace is a Linux application launcher: one borderless palette, summoned
// from anywhere, that finds installed applications and the system commands
// modspace knows. It shows a 750×475 panel at 100% on a 26-point corner, a
// gradient and ink from the selected JSON theme, a floating header and
// footer, and Liquid Glass on the controls that float.
package main

import (
	"log"
	"os"
	"time"

	"github.com/egoist/mygo"
)

func main() {
	// Name the program before GTK starts, so WM_CLASS and the app id are
	// modspace whatever the executable is called.
	setProgramName(appName)
	if err := waitForDisplay(5 * time.Minute); err != nil {
		log.Fatal(err)
	}
	// With the GPU renderer selected, run as a supervised child so a
	// renderer that fails can be retried on the CPU.
	if status, supervised := superviseRenderer(configPath()); supervised {
		os.Exit(status)
	}
	launchView := parseLaunchView(os.Args[1:])
	// GTK themes round a window's corners. On X11 without a compositor
	// that clip is the window's own surface: the rounded-away pixels go
	// black. The palette rounds and clips itself instead (roundWindow),
	// so keep the GTK windows square whatever the theme says.
	_ = mygo.Theme.SetGTKCSS(`
window.mygo-transparent, window.mygo-transparent > contents { background: none; box-shadow: none; }
window { border-radius: 0; }
`)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	cfg := loadConfig(configPath())
	applyRenderer(cfg.Renderer)
	useTheme(cfg.Theme)
	mygo.App.SetName(appName)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	if activeTheme.Dark {
		mygo.Theme.SetSource(mygo.ThemeDark)
	} else {
		mygo.Theme.SetSource(mygo.ThemeLight)
	}
	mygo.App.OnWindowAllClosed(func() {}) // the palette is a panel; modspace runs on

	var l *launcher
	mygo.App.OnSecondInstance(func(args []string, _ string) {
		if l != nil {
			if parseLaunchToggle(args) {
				l.toggle()
				return
			}
			l.showView(parseLaunchView(args))
		}
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		if l != nil {
			l.saveWindowPosition()
			l.quitting = true
		}
	})
	mygo.App.OnQuitCanceled(func() {
		if l != nil {
			l.quitting = false
		}
	})
	mygo.App.WhenReady(func() {
		d := mygo.Screen.PrimaryDisplay()
		m := newMetrics(d, cfg.Scale)
		pm := newPaletteMetrics(m)
		l = newLauncher(cfg, pm, newLook(pm), d)
		l.initialView = launchView
		l.rendererNotice = os.Getenv(rendererFallbackMarker) != ""
		l.ready()
		if l.panel != nil {
			// A supervised GPU run reports its first frame here; a run that
			// never reaches this is retried on the CPU.
			l.panel.OnReadyToShow(signalRendererReady)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
