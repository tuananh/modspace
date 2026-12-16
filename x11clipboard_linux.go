//go:build linux && (amd64 || arm64)

package main

import (
	"bytes"
	"image"
	"os"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

// readX11PNG reads the image/png selection without GDK. xclip-independent:
// X11's own selection protocol, including INCR for large images.
func readX11PNG() []byte {
	if os.Getenv("DISPLAY") == "" {
		return nil
	}
	done := make(chan []byte, 1)
	go func() { done <- readX11PNGSync() }()
	select {
	case png := <-done:
		return png
	case <-time.After(3 * time.Second):
		return nil
	}
}

func readX11PNGSync() []byte {
	conn, err := xgb.NewConn()
	if err != nil {
		return nil
	}
	defer conn.Close()
	setup := xproto.Setup(conn)
	if setup == nil || len(setup.Roots) == 0 {
		return nil
	}
	screen := setup.DefaultScreen(conn)
	win, err := xproto.NewWindowId(conn)
	if err != nil {
		return nil
	}
	if err := xproto.CreateWindowChecked(conn, screen.RootDepth, win, screen.Root,
		0, 0, 1, 1, 0, xproto.WindowClassInputOutput, screen.RootVisual,
		xproto.CwEventMask, []uint32{xproto.EventMaskPropertyChange}).Check(); err != nil {
		return nil
	}
	defer xproto.DestroyWindow(conn, win)

	atom := func(name string) (xproto.Atom, bool) {
		r, err := xproto.InternAtom(conn, false, uint16(len(name)), name).Reply()
		if err != nil || r == nil {
			return 0, false
		}
		return r.Atom, true
	}
	clipboard, ok := atom("CLIPBOARD")
	if !ok {
		return nil
	}
	pngAtom, ok := atom("image/png")
	if !ok {
		return nil
	}
	property, ok := atom("MODSPACE_CLIPBOARD_IMAGE")
	if !ok {
		return nil
	}
	incrAtom, ok := atom("INCR")
	if !ok {
		return nil
	}

	if err := xproto.ConvertSelectionChecked(conn, win, clipboard, pngAtom, property, xproto.TimeCurrentTime).Check(); err != nil {
		return nil
	}
	var notify xproto.SelectionNotifyEvent
	for {
		ev, xerr := conn.WaitForEvent()
		if xerr != nil || ev == nil {
			return nil
		}
		if n, ok := ev.(xproto.SelectionNotifyEvent); ok {
			if n.Requestor == win && n.Selection == clipboard && n.Target == pngAtom {
				notify = n
				break
			}
		}
	}
	if notify.Property == 0 {
		return nil
	}

	get := func(deleteProperty bool) *xproto.GetPropertyReply {
		reply, err := xproto.GetProperty(conn, deleteProperty, win, property, xproto.GetPropertyTypeAny, 0, 0x1fffffff).Reply()
		if err != nil {
			return nil
		}
		return reply
	}
	first := get(false)
	if first == nil {
		return nil
	}
	if first.Type != incrAtom {
		if first.Format != 8 || first.BytesAfter != 0 || len(first.Value) > maxClipImageBytes*2 {
			return nil
		}
		return append([]byte(nil), first.Value...)
	}

	// INCR: deleting the property asks the owner for the first chunk, then
	// each PropertyNotify carries the next chunk; a zero-length chunk ends it.
	if err := xproto.DeletePropertyChecked(conn, win, property).Check(); err != nil {
		return nil
	}
	var out []byte
	for {
		ev, xerr := conn.WaitForEvent()
		if xerr != nil || ev == nil {
			return nil
		}
		pn, ok := ev.(xproto.PropertyNotifyEvent)
		if !ok || pn.Window != win || pn.Atom != property || pn.State != xproto.PropertyNewValue {
			continue
		}
		reply := get(true)
		if reply == nil || reply.Format != 8 {
			return nil
		}
		if reply.ValueLen == 0 {
			break
		}
		if len(out)+len(reply.Value) > maxClipImageBytes*2 {
			return nil
		}
		out = append(out, reply.Value...)
	}
	return out
}

func validPNG(data []byte) bool {
	_, _, err := image.DecodeConfig(bytes.NewReader(data))
	return err == nil
}
