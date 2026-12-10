//go:build !relayonly && windows

package uninstall

const schemeKey = `Software\Classes\magpie`

func extraSchemeKeys() []string { return nil }
