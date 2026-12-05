//go:build relayonly

package shortcut

// Name is what the shortcut and the Installed apps entry are called.
const Name = "Relay Launcher"

// legacyName is the Start menu shortcut a previous build wrote.
const legacyName = "Magpie"

const publisher = "x6.ai"

const aboutURL = "https://x6.ai"

const defaultUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\RelayLauncher`

const defaultAppPath = `Software\Microsoft\Windows\CurrentVersion\App Paths\RelayLauncher.exe`

const legacyUninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\magpie`

const legacyAppPath = `Software\Microsoft\Windows\CurrentVersion\App Paths\magpie.exe`
