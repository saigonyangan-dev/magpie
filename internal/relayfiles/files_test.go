package relayfiles

import (
	"os"
	"path/filepath"
	"testing"
)

func TestZCodePathsIncludeTheRulesFile(t *testing.T) {
	got := Paths("zcode", "/tmp/z/.zcode/v2/config.json")
	want := map[string]bool{
		"/tmp/z/.zcode/v2/config.json":          true,
		"/tmp/z/.zcode/v2/provider_config.json": true,
		"/tmp/z/.zcode/v2/agents-state.json":    true,
	}
	if len(got) != len(want) {
		t.Fatalf("paths %v", got)
	}
	for _, p := range got {
		if !want[p] {
			t.Fatalf("unexpected %s in %v", p, got)
		}
	}
}

func TestBackupRestoresByteForByteUnlessSomethingElseChanged(t *testing.T) {
	root := t.TempDir()
	was := dir
	dir = func() string { return filepath.Join(root, "backups") }
	t.Cleanup(func() { dir = was })

	cfg := filepath.Join(root, "config.toml")
	auth := filepath.Join(root, "auth.json")
	orig := []byte("model = \"mine\"\napproval_policy = \"on-request\"\n")
	if err := os.WriteFile(cfg, orig, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(auth, []byte(`{"auth_mode":"chatgpt"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Begin("codex", []string{cfg, auth}); err != nil {
		t.Fatal(err)
	}
	wrote := []byte("# relay\nmodel = \"relay\"\napproval_policy = \"on-request\"\n")
	if err := os.WriteFile(cfg, wrote, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Seal("codex"); err != nil {
		t.Fatal(err)
	}
	full, err := Restore("codex")
	if err != nil || !full {
		t.Fatalf("restore full=%v err=%v", full, err)
	}
	got, _ := os.ReadFile(cfg)
	if string(got) != string(orig) {
		t.Fatalf("config:\n%s", got)
	}
	if b, _ := os.ReadFile(auth); string(b) != `{"auth_mode":"chatgpt"}` {
		t.Fatalf("auth changed: %s", b)
	}
}

func TestAChangedFileIsLeftForKeyRemoval(t *testing.T) {
	root := t.TempDir()
	was := dir
	dir = func() string { return filepath.Join(root, "backups") }
	t.Cleanup(func() { dir = was })
	cfg := filepath.Join(root, "config.toml")
	os.WriteFile(cfg, []byte("model = \"mine\"\n"), 0o644)
	if _, err := Begin("codex", []string{cfg}); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(cfg, []byte("model = \"relay\"\n"), 0o644)
	if err := Seal("codex"); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(cfg, []byte("model = \"teamo\"\napproval_policy = \"never\"\n"), 0o644)
	full, err := Restore("codex")
	if err != nil || full {
		t.Fatalf("full=%v err=%v", full, err)
	}
	got, _ := os.ReadFile(cfg)
	if string(got) != "model = \"teamo\"\napproval_policy = \"never\"\n" {
		t.Fatalf("rewritten file was restored:\n%s", got)
	}
}

func TestRenameComesBackOnRestore(t *testing.T) {
	root := t.TempDir()
	was := dir
	dir = func() string { return filepath.Join(root, "backups") }
	t.Cleanup(func() { dir = was })
	old := filepath.Join(root, "magpie-models.json")
	neu := filepath.Join(root, "relay-launcher-models.json")
	cfg := filepath.Join(root, "config.toml")
	origCat := []byte("{\"models\":[\"a\"]}\n")
	origCfg := []byte("model_catalog_json = \"magpie-models.json\"\n")
	os.WriteFile(old, origCat, 0o644)
	os.WriteFile(cfg, origCfg, 0o644)
	if _, err := Begin("codex", []string{cfg, old, neu}); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(old, neu); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(cfg, []byte("model_catalog_json = \"relay-launcher-models.json\"\n"), 0o644)
	if err := AdoptRename("codex", old, neu); err != nil {
		t.Fatal(err)
	}
	full, err := Restore("codex")
	if err != nil || !full {
		t.Fatalf("full=%v err=%v", full, err)
	}
	if b, _ := os.ReadFile(old); string(b) != string(origCat) {
		t.Fatalf("old catalog: %s", b)
	}
	if _, err := os.Stat(neu); !os.IsNotExist(err) {
		t.Fatal("renamed catalog left behind")
	}
	if b, _ := os.ReadFile(cfg); string(b) != string(origCfg) {
		t.Fatalf("config: %s", b)
	}
}
