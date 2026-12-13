package caps

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestGLM54FollowsZhipuNotTheBroadZCodeRule(t *testing.T) {
	// ZCode's .*glm-5.* rule offers enabled/disabled and a 200K window.
	// Anchoring stops that rule matching 5.4, and the doc rule supplies
	// the published levels.
	got := Resolve("x6-relay/zhipu/glm-5.4-discount", Input{
		X6Known: true, // the relay listed no levels
	})
	want := []string{"low", "high", "max"}
	if strings.Join(got.Efforts, ",") != strings.Join(want, ",") {
		t.Fatalf("efforts %v", got.Efforts)
	}
	if got.DefaultEffort != "max" || got.Thinking != "forced" {
		t.Fatalf("default %q thinking %q", got.DefaultEffort, got.Thinking)
	}
	if got.Context != 1000000 || got.MaxOutput != 131072 || !got.Vision || !got.Tools {
		t.Fatalf("limits %+v", got)
	}
	if got.EffortField != "reasoning_effort" {
		t.Fatalf("field %q", got.EffortField)
	}
	for _, c := range got.Conflicts {
		if c.Field == "efforts" && strings.Contains(c.Dropped, "enabled") {
			t.Fatalf("broad zcode levels still won: %+v", c)
		}
	}
}

func TestDocsOverrideX6WhenX6OmitsLevels(t *testing.T) {
	got := Resolve("glm-5.3-flash", Input{X6Known: true})
	if strings.Join(got.Efforts, ",") != "low,high,max" || got.Thinking != "forced" {
		t.Fatalf("%+v", got)
	}
}

func TestZCodeBeatsDocsWhenBothMatch(t *testing.T) {
	// ZCode's anchored glm-5.2 rule is high/max. Zhipu's guide lists a
	// wider set. ZCode is the base, so its levels win and the disagreement
	// is recorded.
	got := Resolve("glm-5.2", Input{})
	if strings.Join(got.Efforts, ",") != "high,max" {
		t.Fatalf("efforts %v", got.Efforts)
	}
	found := false
	for _, c := range got.Conflicts {
		if c.Field == "efforts" && c.Source == "zcode" && strings.Contains(c.Dropped, "minimal") {
			found = true
		}
	}
	if !found {
		t.Fatalf("docs disagreement not recorded: %+v", got.Conflicts)
	}
}

func TestX6FillsModelsZCodeDoesNotList(t *testing.T) {
	levels := []string{"low", "medium", "high"}
	for _, id := range []string{"x6-unlisted-model", "x6-unlisted-chat", "x6-unlisted-vision"} {
		got := Resolve("x6-relay/"+id+"-discount", Input{X6Efforts: levels, X6Known: true})
		if strings.Join(got.Efforts, ",") != "low,medium,high" {
			t.Fatalf("%s: %v", id, got.Efforts)
		}
		for _, s := range got.Sources {
			if s == "zcode" {
				t.Fatalf("%s matched a ZCode rule", id)
			}
		}
	}
}

func TestProbeWinsOverDocs(t *testing.T) {
	got := Resolve("glm-5.4", Input{Probe: &Fact{Efforts: []string{"high", "max"}, DefaultEffort: "high"}})
	if strings.Join(got.Efforts, ",") != "high,max" || got.DefaultEffort != "high" {
		t.Fatalf("%+v", got)
	}
	if len(got.Conflicts) == 0 {
		t.Fatal("expected a conflict record")
	}
}

func TestProbeSnapshotCoversAll43(t *testing.T) {
	b, err := os.ReadFile("probe.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Models map[string]struct {
			Changed string `json:"changed"`
			Low     struct {
				Status          any  `json:"status"`
				ReasoningTokens *int `json:"reasoning_tokens"`
			} `json:"low"`
			High struct {
				ReasoningTokens *int `json:"reasoning_tokens"`
			} `json:"high"`
			Dedicated *struct {
				LowReasoning  int `json:"low_reasoning"`
				MaxReasoning  int `json:"max_reasoning"`
				DisableStatus int `json:"disable_thinking_status"`
			} `json:"dedicated"`
		} `json:"models"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Models) != 43 {
		t.Fatalf("probed %d, want 43", len(doc.Models))
	}
	g := doc.Models["zhipu/glm-5.4-discount"]
	if g.Dedicated == nil || g.Dedicated.LowReasoning >= g.Dedicated.MaxReasoning {
		t.Fatalf("glm-5.4 effort did not change reasoning tokens: %+v", g.Dedicated)
	}
	if g.Dedicated.DisableStatus != 200 {
		t.Fatalf("disable status %d", g.Dedicated.DisableStatus)
	}
}

func TestProbeUpstreamReplacesTheRule(t *testing.T) {
	got := Resolve("gemini-4-argon", Input{Probe: &Fact{Upstream: []string{"responses"}}})
	if strings.Join(got.Upstream, ",") != "responses" {
		t.Fatalf("upstream %v", got.Upstream)
	}
}

func TestNormalizeStripsRelaySuffixes(t *testing.T) {
	if got := Normalize("x6-relay/google/gemini-4-argon-default"); got != "gemini-4-argon" {
		t.Fatalf("%s", got)
	}
	if got := Normalize("xai/grok-4.6-discount"); got != "grok-4.6" {
		t.Fatalf("%s", got)
	}
}

func TestNearestEffort(t *testing.T) {
	if got := Nearest("medium", []string{"low", "high", "max"}); got != "high" {
		t.Fatalf("medium -> %s", got)
	}
	if got := Nearest("low", []string{"low", "high", "max"}); got != "low" {
		t.Fatalf("low -> %s", got)
	}
	if !RejectedEffort(400, `{"error":"reasoning_effort is not supported"}`) {
		t.Fatal("should notice an effort 400")
	}
}
