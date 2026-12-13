//go:build windows

package proc

import (
	"path/filepath"

	"github.com/yetone/magpie/internal/appdir"
)

// winVendorDirs are the folders the agents' own installers and Windows'
// package managers put programs in, beyond the ones UserBinDirs always
// lists. Each installer adds its folder to the user's PATH in the
// registry, which a magpie started before it doesn't have (LoginPath is
// read too, but only after these); here they are found even when that
// write didn't happen or was undone.
//
//   - Kimi Code's install.ps1: $KIMI_INSTALL_DIR\bin, else %USERPROFILE%\.kimi-code\bin
//   - Grok Build's install.ps1: $GROK_BIN_DIR, else %USERPROFILE%\.grok\bin
//   - Codex's install.ps1: $CODEX_INSTALL_DIR, else
//     %LOCALAPPDATA%\Programs\OpenAI\Codex\bin
//   - Scoop's shims ($SCOOP, else ~\scoop; $SCOOP_GLOBAL, else
//     %ProgramData%\scoop), winget's Links (per user and machine-wide),
//     Volta's and pnpm's moved homes, nvm-windows' NVM_SYMLINK
func winVendorDirs(home string) []string {
	env := func(k string) string {
		if v := appdir.Getenv(k); filepath.IsAbs(v) {
			return filepath.Clean(v)
		}
		return ""
	}
	join := func(d string, sub ...string) string {
		if d == "" {
			return ""
		}
		return filepath.Join(append([]string{d}, sub...)...)
	}
	or := func(a, b string) string {
		if a != "" {
			return a
		}
		return b
	}
	local := env("LOCALAPPDATA")
	return []string{
		join(or(env("KIMI_INSTALL_DIR"), join(home, ".kimi-code")), "bin"),
		or(env("GROK_BIN_DIR"), join(or(env("GROK_HOME"), join(home, ".grok")), "bin")),
		or(env("CODEX_INSTALL_DIR"), join(local, "Programs", "OpenAI", "Codex", "bin")),
		join(or(env("SCOOP"), join(home, "scoop")), "shims"),
		join(or(env("SCOOP_GLOBAL"), join(env("ProgramData"), "scoop")), "shims"),
		join(local, "Microsoft", "WinGet", "Links"),
		join(env("ProgramFiles"), "WinGet", "Links"),
		join(env("VOLTA_HOME"), "bin"),
		env("PNPM_HOME"),
		env("NVM_SYMLINK"),
	}
}
