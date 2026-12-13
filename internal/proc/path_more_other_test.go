//go:build !windows

package proc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/testenv"
)

// A desktop app opened from the Finder or the Dock has launchd's PATH, and
// when the login shell doesn't answer, an agent installed where a shell
// profile alone puts it on PATH was 未安装 on its card. Each of these
// installers' folders is looked in now: Kimi Code's ~/.kimi-code/bin, Grok
// Build's GROK_BIN_DIR, Pi's managed ~/.pi/agent/bin, an npm prefix
// in NPM_CONFIG_PREFIX, fnm's legacy ~/.fnm, Nix's per-user profile,
// MacPorts' /opt/local/bin.
func TestFindToolInInstallersFolders(t *testing.T) {
	for _, tc := range []struct {
		name, tool string
		dir        func(home, root string) string
		env        map[string]string
	}{
		{"Kimi Code's installer", "kimi", func(h, _ string) string { return filepath.Join(h, ".kimi-code", "bin") }, nil},
		{"Kimi Code's KIMI_INSTALL_DIR", "kimi", func(_, r string) string { return filepath.Join(r, "kimi", "bin") }, map[string]string{"KIMI_INSTALL_DIR": "{root}/kimi"}},
		{"Grok Build's GROK_BIN_DIR", "grok", func(_, r string) string { return filepath.Join(r, "grokbin") }, map[string]string{"GROK_BIN_DIR": "{root}/grokbin"}},
		{"Pi's managed install", "pi", func(h, _ string) string { return filepath.Join(h, ".pi", "agent", "bin") }, nil},
		{"npm prefix from the environment", "gemini", func(_, r string) string { return filepath.Join(r, "npm", "bin") }, map[string]string{"NPM_CONFIG_PREFIX": "{root}/npm"}},
		{"Volta moved by VOLTA_HOME", "qwen", func(_, r string) string { return filepath.Join(r, "volta", "bin") }, map[string]string{"VOLTA_HOME": "{root}/volta"}},
		{"fnm's legacy ~/.fnm", "cline", func(h, _ string) string {
			return filepath.Join(h, ".fnm", "node-versions", "v22.11.0", "installation", "bin")
		}, nil},
		{"Nix's per-user profile", "codex", func(h, _ string) string { return filepath.Join(h, ".nix-profile", "bin") }, nil},
		{"MacPorts", "gemini", func(_, _ string) string { return filepath.Join(os.Getenv(sandboxVar), "system", "opt", "local", "bin") }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			root := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("PATH", t.TempDir())
			for _, k := range []string{"KIMI_INSTALL_DIR", "GROK_BIN_DIR", "GROK_HOME", "NPM_CONFIG_PREFIX", "npm_config_prefix", "VOLTA_HOME", "FNM_DIR", "PNPM_HOME"} {
				t.Setenv(k, "")
			}
			for k, v := range tc.env {
				t.Setenv(k, filepath.Join(root, filepath.Base(v)))
			}
			Forget()
			t.Cleanup(Forget)
			if got := FindTool(tc.tool); got != "" {
				t.Fatalf("found %q before it was installed", got)
			}
			dir := tc.dir(home, root)
			testenv.Program(t, filepath.Join(dir, tc.tool), "#!/bin/sh\n")
			Forget()
			if got := FindTool(tc.tool); got != filepath.Join(dir, tc.tool) {
				t.Fatalf("FindTool(%q) = %q, want %q", tc.tool, got, filepath.Join(dir, tc.tool))
			}
		})
	}
}
