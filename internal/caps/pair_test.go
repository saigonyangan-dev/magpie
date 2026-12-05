package caps

import (
	"crypto/ed25519"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPlanUsesTheModelLevelsTheAgentCanName(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	fact := Resolve("glm-5.4", Input{})
	code := PlanFor("claude", "x6-relay/zhipu/glm-5.4-discount", fact)
	if code.Protocol != "anthropic" || code.EffortWhere != "output_config.effort" {
		t.Fatalf("%+v", code)
	}
	if strings.Join(code.Efforts, ",") != "low,high,max" || code.Effort != "max" {
		t.Fatalf("efforts %v default %s", code.Efforts, code.Effort)
	}
	desk := PlanFor("claude-desktop", "glm-5.4", fact)
	if desk.EffortWhere == "" || strings.Join(desk.Efforts, ",") != "low,high,max" {
		t.Fatalf("%+v", desk)
	}
	codex := PlanFor("codex", "glm-5.4", fact)
	if codex.Protocol != "responses" || strings.Join(codex.Efforts, ",") != "low,high,max" {
		t.Fatalf("%+v", codex)
	}
}

func TestX6FillsAModelTheAgentLayerStillKnows(t *testing.T) {
	fact := Resolve("gemini-4-argon", Input{X6Efforts: []string{"low", "medium", "high"}, X6Known: true})
	got := PlanFor("gemini", "gemini-4-argon", fact)
	if got.Protocol != "gemini" || strings.Join(got.Efforts, ",") != "low,medium,high" {
		t.Fatalf("%+v", got)
	}
}

func TestRewriteMapsEffortAndForcesThinking(t *testing.T) {
	fact := Resolve("glm-5.4", Input{})
	in := []byte(`{"model":"glm-5.4","reasoning_effort":"medium","messages":[{"role":"user","content":"ping"}]}`)
	out := Rewrite("claude", "glm-5.4", "chat", in, fact)
	if !strings.Contains(string(out), `"reasoning_effort":"high"`) || !strings.Contains(string(out), `"type":"enabled"`) {
		t.Fatalf("%s", out)
	}
}

func TestStarSkipHidesTheModelFromEveryAgent(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"schema":1,"revision":"hide","rules":[{"match":"^hy3(?:-discount)?$","layer":"docs","efforts":["low","high"]}],"agents":[{"id":"claude","name":"Claude Code","protocol":"anthropic"}],"overrides":[{"agent":"*","model":"tencent/hy3-discount","skip":true,"note":"502"},{"agent":"claude","model":"glm-5.4","skip":true,"note":"one pair"}]}`)
	sig := ed25519.Sign(priv, body)
	t.Cleanup(func() { _ = installBundled() })
	if err := accept(body, sig, pub, "test"); err != nil {
		t.Fatal(err)
	}
	if !Hidden("x6-relay/tencent/hy3-discount") {
		t.Fatal("star skip did not hide the model")
	}
	if Hidden("glm-5.4") {
		t.Fatal("a one-agent skip hid the model")
	}
	if !PlanFor("codex", "hy3", Resolve("hy3", Input{})).Skip {
		t.Fatal("star skip did not apply to codex")
	}
}

func TestClaudeModelsAreAskedOnMessages(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("probe.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Models map[string]json.RawMessage `json:"models"`
	}
	if json.Unmarshal(b, &doc) != nil || len(doc.Models) != 43 {
		t.Fatalf("probe models %d", len(doc.Models))
	}
	var claude int
	for id := range doc.Models {
		if !strings.Contains(Normalize(id), "claude") {
			continue
		}
		claude++
		got := Upstream(id)
		if len(got) == 0 || got[0] != "anthropic" {
			t.Fatalf("%s upstream %v", id, got)
		}
	}
	if claude == 0 {
		t.Fatal("no claude models in the probe")
	}
	if got := Upstream("google/gemini-4-argon-default"); len(got) == 0 || got[0] != "responses" {
		t.Fatalf("argon upstream %v", got)
	}
}

func TestResponsesToolRefusalMovesGPTToMessages(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	// A live probe on 2026-12-05: Responses accepts tools on every GPT
	// id and is the one that names a picture's color. Chat is the
	// fallback. The 2026-12-04 note that Responses refused tools on
	// three of these is no longer what the relay returns.
	for _, id := range []string{
		"openai/gpt-5.6-sol-discount",
		"openai/gpt-5.6-terra-discount",
		"openai/gpt-6-astra-discount",
		"openai/gpt-6-sol-discount",
		"openai/gpt-6.1-sol-discount",
		"openai/gpt-6.1-terra-discount",
		"openai/gpt-6.2-astra-discount",
		"openai/gpt-6.2-sol-discount",
	} {
		got := Upstream(id)
		if len(got) < 2 || got[0] != "responses" || got[1] != "chat" {
			t.Fatalf("%s upstream %v", id, got)
		}
	}
}

func TestGrokImageIsKept(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	in := []byte(`{"model":"grok-4.7","input":[{"role":"user","content":[{"type":"input_text","text":"color"},{"type":"input_image","image_url":"data:image/png;base64,aaaa"}]}]}`)
	out := Rewrite("*", "x6-relay/xai/grok-4.7-discount", "responses", in, Resolve("grok-4.7", Input{}))
	if !strings.Contains(string(out), "input_image") || !strings.Contains(string(out), "aaaa") || !strings.Contains(string(out), "color") {
		t.Fatalf("grok image was dropped: %s", out)
	}
	if strings.Contains(string(out), ImageNote) {
		t.Fatalf("grok was told the image was omitted: %s", out)
	}
}

func TestTextOnlyRelayModelsDropTheImage(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	in := []byte(`{"model":"m","messages":[{"role":"user","content":[{"type":"text","text":"color"},{"type":"image_url","image_url":{"url":"data:image/png;base64,aaaa"}}]}]}`)
	for _, id := range []string{"deepseek-v4-pro", "hy3", "glm-5.3"} {
		out := Rewrite("*", id, "chat", in, Resolve(id, Input{}))
		if strings.Contains(string(out), "aaaa") || strings.Contains(string(out), "image_url") {
			t.Fatalf("%s kept the image: %s", id, out)
		}
		if !strings.Contains(string(out), ImageNote) || !strings.Contains(string(out), "color") {
			t.Fatalf("%s dropped the note or the text: %s", id, out)
		}
	}
}

func TestHy4KeepsImageInput(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	fact := Resolve("tencent/hy4-discount", Input{})
	if !fact.VisionSet || !fact.Vision {
		t.Fatalf("hy4 vision %+v set %v", fact.Vision, fact.VisionSet)
	}
	if !PlanFor("claude", "tencent/hy4-discount", fact).Image {
		t.Fatal("hy4 was listed text-only")
	}
}

func TestArgonStaysListedForEveryAgent(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	if Hidden("google/gemini-4-argon-default") {
		t.Fatal("gemini-4-argon was hidden")
	}
	if strings.Join(Upstream("google/gemini-4-argon-default"), ",") == "" {
		t.Fatal("gemini-4-argon has no upstream protocol")
	}
	fact := Resolve("google/gemini-4-argon-default", Input{})
	for _, id := range []string{"claude", "claude-desktop", "codex", "gemini", "opencode"} {
		if PlanFor(id, "google/gemini-4-argon-default", fact).Skip {
			t.Fatalf("%s skips gemini-4-argon", id)
		}
	}
}

func TestOverrideSkipsAPairWithoutDroppingTheRest(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	body := []byte(`{"schema":1,"revision":"override","rules":[{"match":"^glm-5\\.4(?:-discount)?$","layer":"docs","efforts":["low","high","max"],"thinking":"forced","defaultEffort":"max"}],"agents":[{"id":"claude","name":"Claude Code","protocol":"anthropic","effortNames":["low","medium","high","max"]},{"id":"codex","name":"Codex","protocol":"responses","effortNames":["low","high","max"]}],"overrides":[{"agent":"claude","model":"glm-5.4","skip":true,"note":"held"}]}`)
	sig := ed25519.Sign(priv, body)
	t.Cleanup(func() { _ = installBundled() })
	if err := accept(body, sig, pub, "test"); err != nil {
		t.Fatal(err)
	}
	fact := Resolve("glm-5.4", Input{})
	p := PlanFor("claude", "glm-5.4", fact)
	if !p.Skip || p.Note != "held" {
		t.Fatalf("%+v", p)
	}
	other := PlanFor("codex", "glm-5.4", fact)
	if other.Skip {
		t.Fatal("override leaked to codex")
	}
}
