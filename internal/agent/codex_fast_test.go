package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
)

func TestCodexFastRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("model = \"gpt\"\nmodel_reasoning_effort = \"high\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := codexFastFile
	codexFastFile = func() string { return filepath.Join(dir, "codex-fast.json") }
	t.Cleanup(func() { codexFastFile = was })

	if CodexFastOn(path) {
		t.Fatal("fast before it was turned on")
	}
	if err := SetCodexFast(path, true); err != nil {
		t.Fatal(err)
	}
	if !CodexFastOn(path) {
		t.Fatal("service_tier is not fast")
	}
	if v, ok := edit.GetTOML(path, "features.fast_mode"); !ok || v != "true" {
		t.Fatalf("features.fast_mode = %q ok=%v", v, ok)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `model = "gpt"`) || !strings.Contains(string(body), `model_reasoning_effort = "high"`) {
		t.Fatalf("the rest of the config changed:\n%s", body)
	}
	if err := SetCodexFast(path, false); err != nil {
		t.Fatal(err)
	}
	if CodexFastOn(path) {
		t.Fatal("still fast after restore")
	}
	if _, ok := edit.GetTOML(path, "features.fast_mode"); ok {
		t.Fatal("features.fast_mode was not there before and is still there")
	}
	if _, ok := edit.GetTOMLTop(path, "service_tier"); ok {
		t.Fatal("service_tier was not there before and is still there")
	}
	if _, err := os.Stat(filepath.Join(dir, "codex-fast.json")); !os.IsNotExist(err) {
		t.Fatal("stash file left behind")
	}
}

func TestCodexFastKeepsAPreviousTier(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("service_tier = \"priority\"\n\n[features]\nfast_mode = false\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	was := codexFastFile
	codexFastFile = func() string { return filepath.Join(dir, "codex-fast.json") }
	t.Cleanup(func() { codexFastFile = was })
	if err := SetCodexFast(path, true); err != nil {
		t.Fatal(err)
	}
	if err := RestoreCodexFast(path); err != nil {
		t.Fatal(err)
	}
	if v, _ := edit.GetTOMLTop(path, "service_tier"); v != "priority" {
		t.Fatalf("tier %q", v)
	}
	if v, ok := edit.GetTOML(path, "features.fast_mode"); !ok || v != "false" {
		t.Fatalf("fast_mode %q ok=%v", v, ok)
	}
}
