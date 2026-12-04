//go:build relayonly

package gateway

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func regexpMust(s string) *regexp.Regexp { return regexp.MustCompile(s) }

func TestRelayAskedIsTheAliasClaudeCodeIsShown(t *testing.T) {
	if !RelayAsked("mythos-x6-0483593808") || !RelayAsked("anthropic/x6-0483593808") {
		t.Fatal("relay alias was not recognized")
	}
	if RelayAsked("mythos-magpie-0483593808") || RelayAsked("claude-haiku-5-5") || RelayAsked("sonnet") {
		t.Fatal("another id was taken for a relay alias")
	}
}

func TestRelayAliasHidesMagpieAndClaude(t *testing.T) {
	effort := shownAlias("x6-relay/openai/gpt-6.2-sol-discount", true)
	plain := shownAlias("x6-relay/qwen/qwen3.7-max-discount", false)
	picker := regexpMust(`^(?:claude-)?(?:fable|mythos)(?:-|$)`)
	if !picker.MatchString(effort) || strings.Contains(effort, "magpie") || strings.Contains(effort, "claude-") || strings.Contains(effort, "gpt") {
		t.Fatalf("effort id %q", effort)
	}
	if picker.MatchString(plain) || strings.Contains(plain, "magpie") || !strings.HasPrefix(plain, "anthropic/x6-") {
		t.Fatalf("plain id %q", plain)
	}
	if !desktopAccepts(effort) || !desktopAccepts(plain) {
		t.Fatalf("desktop drops effort %q or plain %q", effort, plain)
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
	if strings.Contains(alias, "magpie") || strings.Contains(alias, "claude-") || !strings.HasPrefix(alias, "mythos-x6-") {
		t.Fatalf("desktop id %q", alias)
	}
	if !regexpMust(`^(?:claude-)?(?:fable|mythos)(?:-|$)`).MatchString(alias) {
		t.Fatalf("desktop effort check misses %q", alias)
	}
	if got, ok := aliased(alias); !ok || got != fable.ID {
		t.Fatalf("aliased(%q) = %q %v, want %s", alias, got, ok, fable.ID)
	}
	rows := desktopModels([]provider.Entry{fable}, true)
	if len(rows) != 3 {
		t.Fatalf("rows %d, want one per effort", len(rows))
	}
	for _, row := range rows {
		id, _ := row["id"].(string)
		model, level := askedAt(id)
		if level == "" || strings.Contains(id, "mythos") || strings.Contains(id, "gpt") {
			t.Fatalf("row %q level %q", id, level)
		}
		if got, ok := aliased(model); !ok || got != fable.ID {
			t.Fatalf("aliased(%q) = %q %v", model, got, ok)
		}
		name, _ := row["display_name"].(string)
		if !strings.Contains(name, effortTitle(level)) {
			t.Fatalf("name %q does not say %s", name, effortTitle(level))
		}
	}
	legacy := "mythos-magpie-" + aliasNumber(fable.ID)
	if got, ok := aliased(legacy); !ok || got != fable.ID {
		t.Fatalf("legacy %s = %q %v", legacy, got, ok)
	}
}
