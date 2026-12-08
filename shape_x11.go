//go:build linux && (amd64 || arm64)

package main

import (
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

// shapeRoundedWindow cuts an X11 window to the palette's rounded rectangle.
// Without a compositor the square window's corners would otherwise be a
// black box around the palette; the Shape extension makes the desktop show
// through them, no backdrop capture needed.
//
// It is a no-op off X11, where a compositor or the system already rounds the
// window.

type x11Shape struct {
	openDisplay          func(name *byte) uintptr
	closeDisplay         func(dpy uintptr) int32
	shapeRects           func(dpy uintptr, dest uint64, kind int32, xOff, yOff int32, rects *xRectangle, n int32, op int32, ordering int32)
	flush                func(dpy uintptr) int32
	queryPointer         func(dpy uintptr, w uint64, rootReturn, childReturn *uint64, rootX, rootY, winX, winY *int32, mask *uint32) int32
	translateCoordinates func(dpy uintptr, src, dst uint64, srcX, srcY int32, dstX, dstY *int32, child *uint64) int32
	defaultRoot          func(dpy uintptr) uint64
	getGeometry          func(dpy uintptr, d uint64, root *uint64, x, y *int32, width, height, border *uint32, depth *uint32) int32
	gtkNativeSurface     func(native uintptr) uintptr
	x11SurfaceXID        func(surface uintptr) uint64
}

type xRectangle struct {
	X      int16
	Y      int16
	Width  uint16
	Height uint16
}

var (
	shapeOnce sync.Once
	shapeLib  *x11Shape
	shapeErr  error
)

func loadX11Shape() (*x11Shape, error) {
	shapeOnce.Do(func() {
		xlib, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			shapeErr = err
			return
		}
		xext, err := purego.Dlopen("libXext.so.6", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			shapeErr = err
			return
		}
		gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			shapeErr = err
			return
		}
		s := &x11Shape{}
		bind := func(fn any, lib uintptr, name string) bool {
			sym, err := purego.Dlsym(lib, name)
			if err != nil || sym == 0 {
				return false
			}
			purego.RegisterFunc(fn, sym)
			return true
		}
		if !bind(&s.openDisplay, xlib, "XOpenDisplay") ||
			!bind(&s.closeDisplay, xlib, "XCloseDisplay") ||
			!bind(&s.flush, xlib, "XFlush") ||
			!bind(&s.getGeometry, xlib, "XGetGeometry") ||
			!bind(&s.queryPointer, xlib, "XQueryPointer") ||
			!bind(&s.translateCoordinates, xlib, "XTranslateCoordinates") ||
			!bind(&s.defaultRoot, xlib, "XDefaultRootWindow") ||
			!bind(&s.shapeRects, xext, "XShapeCombineRectangles") ||
			!bind(&s.gtkNativeSurface, gtk, "gtk_native_get_surface") ||
			!bind(&s.x11SurfaceXID, gtk, "gdk_x11_surface_get_xid") {
			shapeErr = fmt.Errorf("modspace: cannot bind the X11 shape calls")
			return
		}
		shapeLib = s
	})
	return shapeLib, shapeErr
}

// roundWindow shapes win to a rounded rectangle of radius DIPs.
func roundWindow(win *mygo.Window, radius float32) {
	if win == nil || radius <= 0 || os.Getenv("WAYLAND_DISPLAY") != "" {
		return
	}
	s, err := loadX11Shape()
	if err != nil {
		return
	}
	native := win.NativeHandle()
	if native == 0 {
		return
	}
	surface := s.gtkNativeSurface(native)
	if surface == 0 {
		return
	}
	xid := s.x11SurfaceXID(surface)
	if xid == 0 {
		return
	}
	dpy := s.openDisplay(nil)
	if dpy == 0 {
		return
	}
	defer s.closeDisplay(dpy)

	var root uint64
	var gx, gy int32
	var width, height, border, depth uint32
	if s.getGeometry(dpy, xid, &root, &gx, &gy, &width, &height, &border, &depth) == 0 || width == 0 || height == 0 {
		return
	}
	// The radius is in DIPs; X wants the window's pixels.
	winW, _ := win.Size()
	if winW <= 0 {
		return
	}
	scale := float64(width) / float64(winW)
	r := float64(radius) * scale
	if r <= 0 {
		return
	}
	rects := roundedRects(int(width), int(height), r)
	if len(rects) == 0 {
		return
	}
	const (
		shapeBounding = 0
		shapeSet      = 0
		unsorted      = 0
	)
	s.shapeRects(dpy, xid, shapeBounding, 0, 0, &rects[0], int32(len(rects)), shapeSet, unsorted)
	s.flush(dpy)
}

// roundedRects approximates a rounded rectangle with one scanline rectangle
// per pixel row; the Shape extension holds rectangles, not paths.
func roundedRects(w, h int, radius float64) []xRectangle {
	if w <= 0 || h <= 0 {
		return nil
	}
	r := math.Min(radius, math.Min(float64(w), float64(h))/2)
	rects := make([]xRectangle, 0, h)
	for y := 0; y < h; y++ {
		inset := 0
		if float64(y) < r {
			dy := r - float64(y) - 0.5
			inset = int(math.Ceil(r - math.Sqrt(max(r*r-dy*dy, 0))))
		} else if float64(y) >= float64(h)-r {
			dy := float64(y) - (float64(h) - r) + 0.5
			inset = int(math.Ceil(r - math.Sqrt(max(r*r-dy*dy, 0))))
		}
		if inset < 0 {
			inset = 0
		}
		if inset*2 >= w {
			continue
		}
		rects = append(rects, xRectangle{
			X:      int16(inset),
			Y:      int16(y),
			Width:  uint16(w - 2*inset),
			Height: 1,
		})
	}
	return rects
}

// windowDragHeld reports whether the pointer is in a mod+button-1 drag. The
// window manager starts a move by taking focus, and hiding on that blur would
// abort the move before it begins.
func windowDragHeld() bool {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return false
	}
	s, err := loadX11Shape()
	if err != nil {
		return false
	}
	dpy := s.openDisplay(nil)
	if dpy == 0 {
		return false
	}
	defer s.closeDisplay(dpy)
	root := s.defaultRoot(dpy)
	if root == 0 {
		return false
	}
	var rootReturn, childReturn uint64
	var rootX, rootY, winX, winY int32
	var mask uint32
	if s.queryPointer(dpy, root, &rootReturn, &childReturn, &rootX, &rootY, &winX, &winY, &mask) == 0 {
		return false
	}
	const (
		button1Mask = 1 << 8
		mod4Mask    = 1 << 6
	)
	return mask&(button1Mask|mod4Mask) == button1Mask|mod4Mask
}

// pointerInWindow reports whether the pointer is over win's frame.
func pointerInWindow(win *mygo.Window) bool {
	if win == nil || os.Getenv("WAYLAND_DISPLAY") != "" {
		return false
	}
	s, err := loadX11Shape()
	if err != nil {
		return false
	}
	native := win.NativeHandle()
	if native == 0 {
		return false
	}
	surface := s.gtkNativeSurface(native)
	if surface == 0 {
		return false
	}
	xid := s.x11SurfaceXID(surface)
	if xid == 0 {
		return false
	}
	dpy := s.openDisplay(nil)
	if dpy == 0 {
		return false
	}
	defer s.closeDisplay(dpy)

	var root uint64
	var gx, gy int32
	var width, height, border, depth uint32
	if s.getGeometry(dpy, xid, &root, &gx, &gy, &width, &height, &border, &depth) == 0 || width == 0 || height == 0 {
		return false
	}
	// XGetGeometry's x/y are relative to the window manager's frame; ask
	// for the screen position instead.
	var ax, ay int32
	var translated uint64
	if s.translateCoordinates(dpy, xid, root, 0, 0, &ax, &ay, &translated) == 0 {
		return false
	}
	var rootReturn, childReturn uint64
	var rootX, rootY, winX, winY int32
	var mask uint32
	if s.queryPointer(dpy, root, &rootReturn, &childReturn, &rootX, &rootY, &winX, &winY, &mask) == 0 {
		return false
	}
	return rootX >= ax && rootX < ax+int32(width) && rootY >= ay && rootY < ay+int32(height)
}

// pointerButtonDown reports whether any mouse button is held.
func pointerButtonDown() bool {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return false
	}
	s, err := loadX11Shape()
	if err != nil {
		return false
	}
	dpy := s.openDisplay(nil)
	if dpy == 0 {
		return false
	}
	defer s.closeDisplay(dpy)
	root := s.defaultRoot(dpy)
	if root == 0 {
		return false
	}
	var rootReturn, childReturn uint64
	var rootX, rootY, winX, winY int32
	var mask uint32
	if s.queryPointer(dpy, root, &rootReturn, &childReturn, &rootX, &rootY, &winX, &winY, &mask) == 0 {
		return false
	}
	const buttons = (1 << 8) | (1 << 9) | (1 << 10) | (1 << 11) | (1 << 12)
	return mask&buttons != 0
}

// windowPosition returns the window's actual top-left on the screen. GTK's
// reported bounds do not follow a window the window manager moves itself.
func windowPosition(win *mygo.Window) (int, int, bool) {
	if win == nil || os.Getenv("WAYLAND_DISPLAY") != "" {
		return 0, 0, false
	}
	s, err := loadX11Shape()
	if err != nil {
		return 0, 0, false
	}
	native := win.NativeHandle()
	if native == 0 {
		return 0, 0, false
	}
	surface := s.gtkNativeSurface(native)
	if surface == 0 {
		return 0, 0, false
	}
	xid := s.x11SurfaceXID(surface)
	if xid == 0 {
		return 0, 0, false
	}
	dpy := s.openDisplay(nil)
	if dpy == 0 {
		return 0, 0, false
	}
	defer s.closeDisplay(dpy)
	root := s.defaultRoot(dpy)
	if root == 0 {
		return 0, 0, false
	}
	var x, y int32
	var child uint64
	if s.translateCoordinates(dpy, xid, root, 0, 0, &x, &y, &child) == 0 {
		return 0, 0, false
	}
	return int(x), int(y), true
}
