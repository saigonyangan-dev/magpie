//go:build relayonly

package update

import (
	"path/filepath"
	"strings"
)

const ComEnv = "RELAY_LAUNCHER_COM"
const comName = "RelayLauncher.com"
const comMagic = "\x00relay-launcher-com-target"

func comLabel() string { return "Relay Launcher" }
func comTemp() string  { return ".relay-com-*" }

func comOwner(exe string) bool {
	return strings.EqualFold(filepath.Base(exe), "RelayLauncher.exe")
}
