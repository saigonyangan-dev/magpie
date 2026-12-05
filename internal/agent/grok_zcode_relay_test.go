//go:build relayonly

package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
)

func TestRelayGrokConnectWritesTables(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("GROK_HOME", filepath.Join(home, "grok"))
	if err := provider.Save(provider.Provider{ID: "deepseek", Name: "DeepSeek", Chat: "https://api.deepseek.com/v1", Key: "k", Models: []string{"pro"}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, "grok", "config.toml")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte("# mine\n[models]\ndefault = \"grok-4.6\"\n"), 0o644)
	a := grok(home)
	ref := magpieID + "/deepseek/pro"
	if err := a.Field("model").Set(ref); err != nil {
		t.Fatal(err)
	}
	got, err := edit.GetTOMLTable(path, "model."+strconvQuote(ref))
	if err != nil {
		t.Fatal(err)
	}
	if got["model"] != "deepseek/pro" || got["api_key"] == "" || !strings.HasSuffix(got["base_url"], "/v1") || got["api_backend"] == "" {
		t.Fatalf("table %#v", got)
	}
	if a.Field("model").Get() != ref {
		t.Fatalf("default %q", a.Field("model").Get())
	}
}

func TestRelayZCodeConnectWritesProvider(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	if err := provider.Save(provider.Provider{ID: "deepseek", Name: "DeepSeek", Chat: "https://api.deepseek.com/v1", Key: "k", Models: []string{"pro"}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".zcode", "v2", "config.json")
	os.MkdirAll(filepath.Dir(path), 0o755)
	os.WriteFile(path, []byte(`{"provider":{}}`), 0o644)
	a := zcode(home)
	if err := a.Field("provider").Set(magpieID); err != nil {
		t.Fatal(err)
	}
	var c struct {
		Provider map[string]map[string]any `json:"provider"`
	}
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	p := c.Provider[magpieID]
	opts, _ := p["options"].(map[string]any)
	if p["kind"] != "anthropic" || opts["baseURL"] == "" || opts["apiKey"] == "" {
		t.Fatalf("provider %#v", p)
	}
	rules := filepath.Join(filepath.Dir(path), "provider_config.json")
	if st, err := os.Stat(rules); err != nil || st.Size() == 0 {
		t.Fatalf("provider_config.json: %v", err)
	}
}

func strconvQuote(s string) string {
	return `"` + s + `"`
}
