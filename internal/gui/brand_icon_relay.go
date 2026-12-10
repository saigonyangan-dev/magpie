//go:build relayonly && !nogui

package gui

import _ "embed"

// The customer build's icon is the X6 mark. The Mac and Linux tray tint
// the glyph; Windows' tray and the window use the tile. The exe's own
// icon is the same mark, from the version resource.

//go:embed relayicon/icon-1024.png
var relayAppIcon []byte

//go:embed relayicon/tray.png
var relayTrayIcon []byte

//go:embed relayicon/icon-windows.ico
var relayWinIcon []byte

func init() {
	appIconLarge = relayAppIcon
	trayIcon = relayTrayIcon
	winTrayIcon = relayWinIcon
}
