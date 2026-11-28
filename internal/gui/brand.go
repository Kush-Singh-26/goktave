package gui

import (
	_ "embed"

	ui "github.com/egoist/mygo/ui"
)

//go:embed icon.png
var appIconPNG []byte

var logoBitmap, _ = ui.DecodeBitmap(appIconPNG)
