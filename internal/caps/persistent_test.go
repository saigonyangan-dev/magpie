package caps

import (
	"slices"
	"strings"
	"testing"
)

func TestPersistentOnAstraFromSixThree(t *testing.T) {
	for id, want := range map[string]bool{
		"gpt-6.3-astra":                   true,
		"openai/gpt-6.3-astra-discount":   true,
		"gpt-6.3-astra-2026-12-10":        true,
		"gpt-7-astra":                     true,
		"gpt-6.4-astra":                   true,
		"gpt-6.2-astra":                   false,
		"gpt-6-astra":                     false,
		"gpt-6.3-sol":                     false,
		"gpt-6.3-astra-mini":              false,
		"claude-opus-5-5":                 false,
		"x6-relay/openai/gpt-6.3-astra":   true,
		"openai/gpt-6.2-astra-discount":   false,
		"gpt-6.3-astra-fast-preview-test": false,
	} {
		if got := builtinPersistent(Normalize(id)); got != want {
			t.Errorf("builtinPersistent(%q) = %v, want %v", id, got, want)
		}
	}
}

func TestPersistentLevelsLastNeverDefault(t *testing.T) {
	f := Resolve("openai/gpt-6.3-astra-discount", Input{})
	if f.Persistent != "disabled" {
		t.Fatalf("Persistent = %q, want disabled", f.Persistent)
	}
	if slices.Contains(f.Efforts, PersistentLevel) {
		t.Fatalf("Efforts carry persistent: %v", f.Efforts)
	}
	lv := f.Levels()
	if len(lv) == 0 || lv[len(lv)-1] != PersistentLevel || len(lv) != len(f.Efforts)+1 {
		t.Fatalf("Levels = %v", lv)
	}
	if f.DefaultEffort == PersistentLevel || f.DefaultEffort != "high" {
		t.Fatalf("DefaultEffort = %q, want high", f.DefaultEffort)
	}
	// x6's list naming it some day still keeps it out of the levels
	g := Resolve("gpt-6.3-astra", Input{X6Efforts: []string{"low", "high", "max", "persistent", "disabled"}, X6Known: true})
	if slices.Contains(g.Efforts, "persistent") || slices.Contains(g.Efforts, "disabled") || g.DefaultEffort != "high" {
		t.Fatalf("x6 list: efforts %v default %q", g.Efforts, g.DefaultEffort)
	}
	if h := Resolve("gpt-6.2-astra", Input{}); h.Persistent != "" || slices.Contains(h.Levels(), PersistentLevel) {
		t.Fatalf("gpt-6.2-astra offered persistent: %+v", h)
	}
}

func TestPersistentRuleFieldWins(t *testing.T) {
	doc := `{"rules":[
		{"match":"^gpt-6\\.3-astra$","layer":"modelRules","efforts":["low","medium","high","xhigh","max"],"persistentEffort":"off"},
		{"match":"^gpt-6\\.2-astra$","layer":"modelRules","efforts":["low","high"],"persistentEffort":"disabled"}
	]}`
	was := current.Load()
	current.Store(&installed{rules: compileRules([]byte(doc)), revision: "test"})
	t.Cleanup(func() { current.Store(was) })
	if f := Resolve("gpt-6.3-astra", Input{}); f.Persistent != "" {
		t.Fatalf("off rule: Persistent = %q", f.Persistent)
	}
	if f := Resolve("gpt-6.2-astra-discount", Input{}); f.Persistent != "disabled" || f.Levels()[len(f.Levels())-1] != "persistent" {
		t.Fatalf("rule naming it: %+v", f)
	}
}

func TestPersistentRewrite(t *testing.T) {
	f := Resolve("gpt-6.3-astra", Input{})
	resp := string(Rewrite("codex", "gpt-6.3-astra", "responses", []byte(`{"reasoning":{"effort":"disabled"}}`), f))
	if !strings.Contains(resp, `"effort":"disabled"`) {
		t.Fatalf("responses disabled not kept: %s", resp)
	}
	resp = string(Rewrite("codex", "gpt-6.3-astra", "responses", []byte(`{"reasoning":{"effort":"persistent"}}`), f))
	if !strings.Contains(resp, `"effort":"disabled"`) {
		t.Fatalf("responses persistent not sent as disabled: %s", resp)
	}
	chat := string(Rewrite("opencode", "gpt-6.3-astra", "chat", []byte(`{"reasoning_effort":"persistent"}`), f))
	if !strings.Contains(chat, `"reasoning_effort":"max"`) {
		t.Fatalf("chat persistent not max: %s", chat)
	}
	msg := string(Rewrite("claude", "gpt-6.3-astra", "anthropic", []byte(`{"output_config":{"effort":"persistent"}}`), f))
	if !strings.Contains(msg, `"effort":"max"`) {
		t.Fatalf("messages persistent not max: %s", msg)
	}
	// a model without it: Responses disabled is its strongest, not its first
	g := Resolve("gpt-6.2-astra", Input{})
	other := string(Rewrite("codex", "gpt-6.2-astra", "responses", []byte(`{"reasoning":{"effort":"disabled"}}`), g))
	if !strings.Contains(other, `"effort":"`+Nearest("max", g.Efforts)+`"`) {
		t.Fatalf("gpt-6.2-astra disabled: %s (efforts %v)", other, g.Efforts)
	}
	// a Chat "disabled" is no persistent, as before
	if IsPersistent("chat", "disabled") || !IsPersistent("responses", "DISABLED") || !IsPersistent("anthropic", "persistent") {
		t.Fatal("IsPersistent")
	}
	if Nearest("persistent", []string{"low", "high", "xhigh"}) != "xhigh" {
		t.Fatal("Nearest persistent without it is not the strongest")
	}
}
