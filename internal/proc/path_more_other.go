//go:build !windows

package proc

import (
	"os"
	"path/filepath"
)

// vendorDirs are the folders the agents' own installers and the Node
// managers put programs in that a shell profile adds to PATH, beyond the
// ones userDirs always lists: a desktop app opened from the Finder or the
// Dock has none of them, and when the login shell doesn't answer (a
// profile slower than shellAsk, one that never returns) the card said
// 未安装 for an agent a terminal runs.
//
//   - Kimi Code's install.sh: $KIMI_INSTALL_DIR/bin, ~/.kimi-code/bin
//   - Grok Build's install.sh: $GROK_BIN_DIR, else ~/.grok/bin
//   - Codex's install.sh: $CODEX_INSTALL_DIR (else ~/.local/bin, listed)
//   - Qwen Code's standalone installer: $QWEN_INSTALL_BIN_DIR
//   - Pi's managed install: <PI_CODING_AGENT_DIR or ~/.pi/agent>/bin when
//     none of ~/.local/bin, ~/bin, Homebrew's bin is on PATH (it takes
//     ~/bin only when PATH already has it, so the login shell's PATH
//     covers that one; ~/bin is not listed here, where the tests keep
//     their inert stand-ins, testenv's inertTools)
//   - npm's prefix set in the environment (NPM_CONFIG_PREFIX), Volta's,
//     asdf's and mise's data folders moved by their variables, pnpm's
//     PNPM_HOME, yarn's global bin
//   - Nix's per-user profile
func vendorDirs(home string) []string {
	var out []string
	env := func(k string) string {
		if v := os.Getenv(k); filepath.IsAbs(v) {
			return filepath.Clean(v)
		}
		return ""
	}
	add := func(d string) {
		if d != "" {
			out = append(out, d)
		}
	}
	join := func(d, sub string) string {
		if d == "" {
			return ""
		}
		return filepath.Join(d, sub)
	}
	add(join(env("KIMI_INSTALL_DIR"), "bin"))
	add(env("GROK_BIN_DIR"))
	add(join(env("GROK_HOME"), "bin"))
	add(env("CODEX_INSTALL_DIR"))
	add(env("QWEN_INSTALL_BIN_DIR"))
	add(join(env("PI_CODING_AGENT_DIR"), "bin"))
	for _, k := range []string{"NPM_CONFIG_PREFIX", "npm_config_prefix"} {
		add(join(env(k), "bin"))
	}
	add(join(env("VOLTA_HOME"), "bin"))
	add(join(env("ASDF_DATA_DIR"), "shims"))
	add(join(env("MISE_DATA_DIR"), "shims"))
	add(join(env("XDG_DATA_HOME"), "mise/shims"))
	add(env("PNPM_HOME"))
	if home == "" || !filepath.IsAbs(home) {
		return out
	}
	for _, d := range []string{".kimi-code/bin", ".grok/bin", ".pi/agent/bin",
		".yarn/bin", ".config/yarn/global/node_modules/.bin", ".nix-profile/bin", ".linuxbrew/bin"} {
		out = append(out, filepath.Join(home, d))
	}
	return out
}

// packagerDirs are the bin folders of the package managers outside
// Homebrew that put programs outside the home: MacPorts' /opt/local/bin,
// Homebrew on Linux, Nix's default and per-user profiles and NixOS's
// system one, snap's. As SystemDirs gives them, so a test never reads the
// machine's own.
func packagerDirs() []string {
	dirs := []string{"/opt/local/bin", "/home/linuxbrew/.linuxbrew/bin", "/nix/var/nix/profiles/default/bin", "/run/current-system/sw/bin", "/snap/bin"}
	name := os.Getenv("USER")
	if name == "" {
		name = os.Getenv("LOGNAME")
	}
	if name != "" && filepath.Base(name) == name {
		dirs = append(dirs, filepath.Join("/etc/profiles/per-user", name, "bin"))
	}
	return SystemDirs(dirs...)
}
