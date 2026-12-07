// Cue is a Linux application launcher: one borderless dark palette,
// summoned from anywhere, that finds installed applications and the system
// commands Cue knows. It shows a 750×475 panel at 100% on a 26-point
// corner, a deep charcoal gradient, white ink at fixed alphas, a floating
// header and footer, and Liquid Glass on the controls that float.
package main

import (
	"log"

	"github.com/egoist/mygo"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	cfg := loadConfig(configPath())
	mygo.App.SetName(appName)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.Theme.SetSource(mygo.ThemeDark)
	mygo.App.OnWindowAllClosed(func() {}) // the palette is a panel; Cue runs on

	var l *launcher
	mygo.App.OnSecondInstance(func([]string, string) {
		if l != nil {
			l.show()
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
		l.ready()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
