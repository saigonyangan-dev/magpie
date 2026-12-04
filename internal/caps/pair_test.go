package caps

import (
	"crypto/ed25519"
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
