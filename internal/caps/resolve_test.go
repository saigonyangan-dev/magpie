package caps

import (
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

func TestGLM52KeepsTheWiderSet(t *testing.T) {
	got := Resolve("glm-5.2", Input{})
	if strings.Join(got.Efforts, ",") != "none,minimal,low,medium,high,xhigh,max" {
		t.Fatalf("%v", got.Efforts)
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
