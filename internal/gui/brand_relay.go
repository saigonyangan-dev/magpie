//go:build relayonly

package gui

// productName is the name a customer build shows. Internal identifiers
// and the config folder stay magpie. The Windows installer ships the
// program as RelayLauncher.exe.
func productName() string { return "Relay Launcher" }

// updatesOff: a relay build must not take upstream magpie's feed. Accepting
// that update would replace this program with stock magpie.
func updatesOff() bool { return true }
