package gateway

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

// GPT-6.3 Astra's Persistent (Codex's 持续): "persistent" in a model's
// levels, "disabled" on the Responses API, the strongest level elsewhere
// (yetone/magpie abf64d513, carried to Relay Launcher v0.1.29).
func TestPersistentFitsAndReads(t *testing.T) {
	astra := []string{"none", "minimal", "low", "medium", "high", "xhigh", "max", "persistent"}
	if got := fitEffort("persistent", astra); got != "persistent" {
		t.Fatalf("fitEffort on a list with it = %q", got)
	}
	if got := fitEffort("persistent", astra[:7]); got != "max" {
		t.Fatalf("fitEffort on a list without it = %q", got)
	}
	if got := fitEffort("persistent", []string{"low", "high"}); got != "high" {
		t.Fatalf("fitEffort strongest below = %q", got)
	}
	if got := fitEffort("persistent", nil); got != "max" {
		t.Fatalf("fitEffort unknown levels = %q", got)
	}
	if responsesEffort("disabled") != "persistent" || responsesEffort(" Disabled ") != "persistent" || responsesEffort("high") != "high" {
		t.Fatal("responsesEffort")
	}
	if effortOf("disabled") != "" || effortOf("persistent") != "persistent" {
		t.Fatal("effortOf: a Chat or Anthropic disabled stays no level")
	}
	if budgetOf("persistent") != budgetOf("max") {
		t.Fatal("budgetOf persistent")
	}
	if got := ByStrength([]string{"persistent", "high", "max"}); got[len(got)-1] != "persistent" {
		t.Fatalf("ByStrength = %v", got)
	}
}

func TestPersistentBuiltOnResponsesAsDisabled(t *testing.T) {
	body := string(buildResponses(&Request{Effort: "persistent"}, "gpt-6.3-astra", "", false))
	if !strings.Contains(body, `"effort":"disabled"`) || strings.Contains(body, `"persistent"`) {
		t.Fatalf("built: %s", body)
	}
	r, err := readResponsesFor([]byte(`{"model":"gpt-6.3-astra","input":"hi","reasoning":{"effort":"disabled"}}`), false, false)
	if err != nil || r.Effort != "persistent" || r.ThinkOff {
		t.Fatalf("read: %+v %v", r, err)
	}
}

func TestPersistentAskedOnResponsesFirst(t *testing.T) {
	chatFirst := []provider.Protocol{provider.Chat, provider.Responses, provider.Anthropic}
	if got := persistentFirst(chatFirst, true); got[0] != provider.Responses || got[1] != provider.Chat || got[2] != provider.Anthropic {
		t.Fatalf("persistentFirst = %v", got)
	}
	if got := persistentFirst(chatFirst, false); got[0] != provider.Chat {
		t.Fatalf("not persistent moved: %v", got)
	}
	if got := persistentFirst([]provider.Protocol{provider.Chat, provider.Anthropic}, true); got[0] != provider.Chat {
		t.Fatalf("no Responses to move to: %v", got)
	}
	if chatFirst[0] != provider.Chat {
		t.Fatal("persistentFirst changed its input")
	}
}

func TestPersistentNeverAnEffortUpdate(t *testing.T) {
	body := []byte(`{"model":"m","input":[{"type":"message","role":"user","content":"hi"}],"reasoning":{"effort":"disabled"}}`)
	for _, e := range []string{"persistent", "disabled"} {
		if _, ok := withEffortUpdates("conv-p", "who", "m", e, body); ok {
			t.Fatalf("%s sent as an effort update", e)
		}
	}
}
