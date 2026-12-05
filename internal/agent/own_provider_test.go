package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoveOwnProviderTable(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	cfg := filepath.Join(dir, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(cfg), 0o755); err != nil {
		t.Fatal(err)
	}
	in := "model_provider = \"" + magpieID + "\"\n\n[model_providers." + magpieID + "]\nname = \"x\"\nbase_url = \"http://127.0.0.1:3426/v1\"\n\n[model_providers.other]\nname = \"keep\"\n"
	if err := os.WriteFile(cfg, []byte(in), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveOwnProviderTable(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "model_providers."+magpieID) {
		t.Fatalf("table stayed:\n%s", b)
	}
	if !strings.Contains(string(b), "model_providers.other") || !strings.Contains(string(b), "keep") {
		t.Fatalf("other provider removed:\n%s", b)
	}
}
