// Package goktave holds assets shared by the app's commands.
package goktave

import _ "embed"

// AppIcon is the app's icon. A packaged build takes resources/icon.png for
// its bundle; embedded here, it also reaches the Dock and taskbar when the
// app runs unbundled, as from go run.
//
//go:embed resources/icon.png
var AppIcon []byte
