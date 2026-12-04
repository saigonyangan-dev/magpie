//go:build relayonly

package agent

// desktopProfileID is Relay Launcher's profile in Desktop's configLibrary.
// The last part is "relay1" in hex, not "magpie".
const desktopProfileID = "00000000-0000-4000-8000-72656c617931"

// desktopLegacyProfileID is the upstream magpie profile id (the last part
// is "magpie" in hex). A machine upgraded from a build that wrote it
// still has that file; connect, sync and uninstall remove it.
const desktopLegacyProfileID = "00000000-0000-4000-8000-6d6167706965"
