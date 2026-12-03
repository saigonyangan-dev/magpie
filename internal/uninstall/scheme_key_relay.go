//go:build relayonly && windows

package uninstall

const schemeKey = `Software\Classes\relay-launcher`

func extraSchemeKeys() []string { return []string{`Software\Classes\magpie`} }
