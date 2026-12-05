//go:build relayonly

package agent

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
)

func TestRelayClaudePickerDropsMagpieAliases(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Chat: "http://127.0.0.1:1/v1", Key: "k",
		Models: []string{"anthropic/claude-sonnet-4-5-discount"}}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetModelEfforts("x6-relay/anthropic/claude-sonnet-4-5-discount", []string{"low", "high", "max"}); err != nil {
		t.Fatal(err)
	}
	var id string
	for _, e := range provider.Catalog() {
		if strings.HasSuffix(e.ID, "claude-sonnet-4-5-discount") {
			id = e.ID
		}
	}
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{"modelSettings":{"mythos-magpie-0123456789":{"autoCompactWindow":200000},"anthropic/magpie-0123456789":{"autoCompactWindow":100000}}}`)
	if err := claude(home).Field("model").Set(id); err != nil {
		t.Fatal(err)
	}
	raw := readFile(path)
	if strings.Contains(raw, "magpie") {
		t.Fatalf("settings still say magpie:\n%s", raw)
	}
	caps, _ := edit.GetJSON(path, "env."+claudeCapsEnv)
	if !strings.Contains(caps, "claude-sonnet-4-5=effort,max_effort") || !strings.Contains(caps, "mythos-x6-") {
		t.Fatalf("caps %q", caps)
	}
	model, _ := edit.GetJSON(path, "model")
	if !strings.HasPrefix(model, "mythos-x6-") || strings.Contains(model, "claude-") || strings.Contains(model, "magpie") {
		t.Fatalf("model %q", model)
	}
}
