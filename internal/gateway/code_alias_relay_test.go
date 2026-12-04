//go:build relayonly

package gateway

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestRelayAliasHidesMagpieAndClaude(t *testing.T) {
	id := "relay-launcher/x6-relay/anthropic/claude-fable-5-2-discount"
	alias := CodeAlias(id)
	if alias == "" || strings.Contains(alias, "magpie") || strings.Contains(alias, "claude-") {
		t.Fatalf("alias %q", alias)
	}
	if !strings.HasPrefix(alias, "x6-anthropic-fable-5-2-discount-") {
		t.Fatalf("alias %q", alias)
	}
	plain := CodeAlias("openai/gpt-6")
	if plain != "" {
		t.Fatalf("a non-relay id was aliased: %q", plain)
	}
}

func TestRelayAliasResolvesAndLegacyMagpieStillDoes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Chat: "http://127.0.0.1:1/v1", Key: "k",
		Models: []string{"anthropic/claude-fable-5-2-discount", "openai/gpt-6.2-sol-discount"}}); err != nil {
		t.Fatal(err)
	}
	if err := provider.SetModelEfforts("x6-relay/anthropic/claude-fable-5-2-discount", []string{"low", "high", "max"}); err != nil {
		t.Fatal(err)
	}
	var fable provider.Entry
	for _, e := range provider.Catalog() {
		if e.Model == "anthropic/claude-fable-5-2-discount" {
			fable = e
		}
	}
	if fable.ID == "" {
		t.Fatal("fable not in the catalog")
	}
	alias := DesktopID(fable)
	if strings.Contains(alias, "magpie") || strings.Contains(alias, "claude-") || !strings.HasPrefix(alias, "x6-") {
		t.Fatalf("desktop id %q", alias)
	}
	if got, ok := aliased(alias); !ok || got != fable.ID {
		t.Fatalf("aliased(%q) = %q %v, want %s", alias, got, ok, fable.ID)
	}
	legacy := "mythos-magpie-" + aliasNumber(fable.ID)
	if got, ok := aliased(legacy); !ok || got != fable.ID {
		t.Fatalf("legacy %s = %q %v", legacy, got, ok)
	}
}
