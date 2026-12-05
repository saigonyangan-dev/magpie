//go:build relayonly

package appdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRelayConfigIgnoresMagpie(t *testing.T) {
	t.Setenv("APPIMAGE", "")
	t.Cleanup(func() { UseExecutable("") })
	UseExecutable("")
	home := t.TempDir()
	t.Setenv(homeVar(), home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	old := filepath.Join(home, ".config", "magpie")
	if err := os.MkdirAll(old, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "providers.json"), []byte(`{"providers":[{"id":"upstream"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got := Config()
	if filepath.Base(got) != "relay-launcher" || filepath.Dir(got) != filepath.Join(home, ".config") {
		t.Fatal(got)
	}
	if _, err := os.Stat(filepath.Join(got, "providers.json")); !os.IsNotExist(err) {
		t.Fatal("relay config read the upstream folder")
	}
	b, err := os.ReadFile(filepath.Join(old, "providers.json"))
	if err != nil || string(b) != `{"providers":[{"id":"upstream"}]}` {
		t.Fatal("upstream config was changed")
	}
}
