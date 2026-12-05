//go:build !relayonly

package agent

// desktopProfileID is magpie's profile in Desktop's configLibrary: a
// UUID like the ones Desktop makes, its last part "magpie" in hex.
const desktopProfileID = "00000000-0000-4000-8000-6d6167706965"

// desktopLegacyProfileID is a profile id a previous build wrote and this
// one should remove. None for the upstream id itself.
const desktopLegacyProfileID = ""
