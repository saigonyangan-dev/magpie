package relayhome

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A customer with only Kimi Code Desktop (or Hermes Desktop, or the
// Factory App) and no CLI saw the card 未安装, as with OpenCode: the CLI
// card's agent shares one config with its desktop app (Spec.Shared), so
// the app alone is the agent installed. Here Kimi Code Desktop's deb
// (/opt/Kimi Code); its config folder alone is still no sign of it.
func TestSharedCLICardCountsItsDesktopApp(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the deb's layout")
	}
	home := emptyHome(t)
	root := t.TempDir()
	t.Setenv("MAGPIE_TEST_SANDBOX", root)
	t.Setenv("XDG_DATA_HOME", filepath.Join(root, "share"))
	t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "none"))
	t.Setenv("KIMI_CODE_HOME", "")
	os.MkdirAll(filepath.Join(home, ".kimi-code"), 0o755)
	os.WriteFile(filepath.Join(home, ".kimi-code", "config.toml"), []byte("default_model = \"k2\"\n"), 0o644)
	s := specByID(t, "kimi")
	if !s.Shared {
		t.Fatal("Kimi Code's card is no longer one config for CLI and app")
	}
	if c := cardFor(s); c.Installed {
		t.Fatal("the config folder alone counted as Kimi Code installed")
	}
	dir := filepath.Join(root, "system", "opt", "Kimi Code")
	for _, f := range []string{"kimi-code", filepath.Join("resources", "app.asar")} {
		p := filepath.Join(dir, f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if c := cardFor(s); !c.Installed {
		t.Fatal("Kimi Code Desktop alone: card not installed")
	}
}
