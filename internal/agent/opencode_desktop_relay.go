package agent

import "strings"

// Relay Launcher (2026-12-14, 杨总): OpenCode's CLI and its desktop apps
// are told apart on the main screen, and both are opened, connected and
// restarted. Finding the apps is upstream's (opencode_desktop.go); what
// is here is the launcher's: how a running app is found on Windows for a
// force restart, and what the card shows.

// openCodeWinApps are OpenCode's desktop apps as a Windows force restart
// finds them running: each build's executable (OpenCode.exe, OpenCode
// Beta.exe, OpenCode Dev.exe, Rune's opencode-desktop.exe) in its
// installer's folder under %LOCALAPPDATA%\Programs, or in the folder its
// installer registered (one the user picked).
func openCodeWinApps() []restartable {
	var out []restartable
	for _, b := range openCodeDesktop.builds() {
		if b.win == "" {
			continue
		}
		b := b
		parts := strings.FieldsFunc(b.win, func(r rune) bool { return r == '/' || r == '\\' })
		if len(parts) < 2 {
			continue
		}
		folder, exe := parts[0], parts[len(parts)-1]
		out = append(out, restartable{winExe: exe, win: func(image string) bool {
			if !winBase(image, exe) {
				return false
			}
			if winHas(image, `\`+folder+`\`) {
				return true
			}
			dir, _ := b.registered()
			return winInDir(image, dir)
		}})
	}
	return out
}

// OpenCodeInstall is what of OpenCode is installed here, for the
// launcher's card: its CLI (the opencode the terminal runs, on PATH or in
// ~/.opencode/bin and the other folders installers use) and its desktop
// app (any build opencode_desktop.go knows), each with its version where
// one is known. The two read one config, so either is OpenCode installed.
type OpenCodeInstall struct {
	CLI        bool
	CLIVersion string
	App        bool
	AppVersion string
}

// Variant is "cli", "app" or "both"; "" when neither is here.
func (o OpenCodeInstall) Variant() string {
	switch {
	case o.CLI && o.App:
		return "both"
	case o.CLI:
		return "cli"
	case o.App:
		return "app"
	}
	return ""
}

// OpenCodeInstalled reads a, OpenCode's agent, for its card. The app's
// version is its bundle's or registered one, else the version of the CLI
// it carries (opencode-cli.version), which Electron's build stamps with
// its own.
func OpenCodeInstalled(a *Agent) OpenCodeInstall {
	var o OpenCodeInstall
	if a == nil || a.WSL != "" {
		return o
	}
	if a.BinPath() != "" {
		o.CLI = true
		o.CLIVersion = a.InstalledVersion()
	}
	if a.HasApp() {
		o.App = true
		o.AppVersion = a.AppVersion()
		if o.AppVersion == "" {
			o.AppVersion = OpenCodeDesktopCLIVersion()
		}
	}
	return o
}
