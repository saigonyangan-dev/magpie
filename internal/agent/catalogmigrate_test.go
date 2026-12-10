package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrateCodexCatalogRenamesTheMagpieFile(t *testing.T) {
	if magpieID == "magpie" {
		t.Skip("stock magpie keeps magpie-models.json")
	}
	dir := t.TempDir()
	old := filepath.Join(dir, "magpie-models.json")
	if err := os.WriteFile(old, []byte(`{"models":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := "model_provider = \"relay-launcher\"\nmodel_catalog_json = \"magpie-models.json\"\n"
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	migrateCodexCatalog(dir)
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("magpie-models.json still there")
	}
	b, err := os.ReadFile(filepath.Join(dir, codexModelsFile()))
	if err != nil || string(b) != `{"models":[]}` {
		t.Fatalf("renamed catalog: %v %q", err, b)
	}
	got, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	if err != nil || strings.Contains(string(got), "magpie-models.json") || !strings.Contains(string(got), codexModelsFile()) {
		t.Fatalf("config: %v %s", err, got)
	}
}
