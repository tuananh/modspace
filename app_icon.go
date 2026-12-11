package main

import (
	_ "embed"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed resources/icon.png
var embeddedAppIcon []byte

var (
	appIconOnce sync.Once
	appIconBmp  *ui.Bitmap
)

func modspaceAppIcon() *ui.Bitmap {
	appIconOnce.Do(func() {
		appIconBmp, _ = ui.DecodeBitmapScaled(embeddedAppIcon, 128)
	})
	return appIconBmp
}
