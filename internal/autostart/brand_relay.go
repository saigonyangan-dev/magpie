//go:build relayonly

package autostart

const label = "x6.relay-launcher"

func runName() string     { return "Relay Launcher" }
func desktopFile() string { return "relay-launcher.desktop" }
func entryName() string   { return "Relay Launcher" }
func entryComment() string {
	return "one key, every model"
}
