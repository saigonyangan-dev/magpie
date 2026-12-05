//go:build relayonly

package provider

// relayPresetOnly is the customer build (-tags relayonly). The add sheet
// lists x6-relay alone. The choice is made at compile time, so a shipped
// binary cannot be switched back to the rest of the presets.
func relayPresetOnly() bool { return true }
