package agent

import (
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/catalog"
	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/provider"
)

// TestClaude1MMarked: every name magpie hands Claude Code for a model of a
// 1M window carries [1m], however it was set: Claude Code 2.1.284 and before
// take "claude/claude-opus-5-5" unmarked for 200K, whatever
// CLAUDE_CODE_MAX_CONTEXT_TOKENS says, and compact it again and again
// ("Autocompact is thrashing").
func TestClaude1MMarked(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	if err := provider.Save(provider.Provider{ID: "v", Name: "V", Chat: "https://example.test/v1", Key: "k",
		Models: []string{"small", "big"}}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive("v", "https://example.test/v1", []catalog.Model{
		{ID: "small", Context: 200000}, {ID: "big", Context: 1000000},
	}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{}`)
	a := claude(home)
	get := func(k string) string {
		if k == "model" {
			return writtenModel(path)
		}
		v, _ := edit.GetJSON(path, k)
		return v
	}
	set := func(key, v string) {
		t.Helper()
		if err := a.Field(key).Set(v); err != nil {
			t.Fatal(err)
		}
	}
	names := []string{"model", "env.ANTHROPIC_SMALL_FAST_MODEL"}
	for _, tier := range claudeTiers {
		if tier != "fable" { // left unset on a model that is no Fable (#2090)
			names = append(names, "env."+tierEnv(tier))
		}
	}

	for _, v := range []string{"v/big", "v/big[1m]"} {
		set("model", v)
		for _, k := range names {
			if got := get(k); got != "v/big[1m]" {
				t.Fatalf("model %q: %s = %q, want v/big[1m]", v, k, got)
			}
		}
	}
	// a tier set on its own is marked too; a 200K one is not
	set("model", "v/small")
	if got := get("model"); got != "v/small" {
		t.Fatalf("a 200K model got marked: %q", got)
	}
	// a 1M model on the X6 relay is not marked: Claude Code 2.1.335
	// refuses that id and does not send the turn
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6 Relay", Chat: "https://api.x6.ai/v1", Key: "k",
		Models: []string{"wide"}}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive("x6-relay", "https://api.x6.ai/v1", []catalog.Model{{ID: "wide", Context: 1000000}}); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"x6-relay/wide", "x6-relay/wide[1m]"} {
		set("model", v)
		if got := get("model"); got != "x6-relay/wide" {
			t.Fatalf("x6-relay model %q written as %q", v, got)
		}
	}
	set("haiku", "v/big")
	for _, k := range []string{"env." + tierEnv("haiku"), "env.ANTHROPIC_SMALL_FAST_MODEL"} {
		if got := get(k); got != "v/big[1m]" {
			t.Fatalf("haiku on v/big: %s = %q", k, got)
		}
	}
}

func TestClaudeDisconnectDropsEmptyEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	if err := provider.Save(provider.Provider{ID: "v", Name: "V", Chat: "https://example.test/v1", Key: "k", Models: []string{"small"}}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive("v", "https://example.test/v1", []catalog.Model{{ID: "small", Context: 200000}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{"model":"claude-sonnet"}`)
	a := claude(home)
	if err := a.Field("model").Set("v/small"); err != nil {
		t.Fatal(err)
	}
	if _, ok := edit.GetJSON(path, "env.ANTHROPIC_BASE_URL"); !ok {
		t.Fatal("connect did not write env")
	}
	if err := a.Unwire(); err != nil {
		t.Fatal(err)
	}
	if _, ok := edit.GetJSONRaw(path, "env"); ok {
		t.Fatal("disconnect left an env object magpie created")
	}
	if got, _ := edit.GetJSON(path, "model"); got != "claude-sonnet" {
		t.Fatalf("model = %q", got)
	}
}

func TestClaudeDisconnectKeepsExistingEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	if err := provider.Save(provider.Provider{ID: "v", Name: "V", Chat: "https://example.test/v1", Key: "k", Models: []string{"small"}}); err != nil {
		t.Fatal(err)
	}
	if err := catalog.SaveLive("v", "https://example.test/v1", []catalog.Model{{ID: "small", Context: 200000}}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".claude", "settings.json")
	writeFile(t, path, `{"model":"claude-sonnet","env":{"KEEP":"1"}}`)
	a := claude(home)
	if err := a.Field("model").Set("v/small"); err != nil {
		t.Fatal(err)
	}
	if err := a.Unwire(); err != nil {
		t.Fatal(err)
	}
	if got, _ := edit.GetJSON(path, "env.KEEP"); got != "1" {
		t.Fatalf("env.KEEP = %q", got)
	}
}

func TestClaudeFirstCall(t *testing.T) {
	opts := []Option{
		{Value: "magpie/x6-relay/openai/gpt-6.2-sol-discount", Ref: "x6-relay/openai/gpt-6.2-sol-discount"},
		{Value: "magpie/x6-relay/anthropic/claude-haiku-5-5-discount", Ref: "x6-relay/anthropic/claude-haiku-5-5-discount"},
		{Value: "magpie/other/claude-sonnet", Ref: "other/claude-sonnet"},
	}
	if got := claudeFirstCall(opts[0].Value, opts); got != opts[1].Value {
		t.Fatalf("gpt pick: got %q", got)
	}
	if got := claudeFirstCall(opts[1].Value, opts); got != "" {
		t.Fatalf("claude pick should stay: %q", got)
	}
	if got := claudeFirstCall(opts[2].Value, opts); got != "" {
		t.Fatalf("another provider should stay: %q", got)
	}
}
