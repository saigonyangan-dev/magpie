//go:build !relayonly

package provider

// relayPresetOnly reports whether this binary lists only the X6 relay
// preset. Customer builds pass -tags relayonly (relay_preset_only.go).
// Every other build, the test suite included, keeps upstream's presets.
func relayPresetOnly() bool { return false }
