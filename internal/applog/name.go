//go:build !relayonly

package applog

// startedName is the first word of the startup line. A relay build says
// Relay Launcher.
func startedName() string { return "magpie" }
