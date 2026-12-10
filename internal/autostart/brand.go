//go:build !relayonly

package autostart

const label = "com.yetone.magpie"

func runName() string     { return "magpie" }
func desktopFile() string { return "magpie.desktop" }
func entryName() string   { return "magpie" }
func entryComment() string {
	return "one place to pick every agent's model"
}
