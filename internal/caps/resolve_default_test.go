package caps

import "testing"

// x6's /v1/models lists reasoning_efforts with no default: a model whose
// sources name none starts at high where it has it (max ran every turn at
// the slowest, dearest level), else at its top level. A default a source
// names is kept.
func TestResolveFallbackEffortIsHigh(t *testing.T) {
	for _, c := range []struct {
		efforts []string
		want    string
	}{
		{[]string{"low", "medium", "high", "xhigh", "max"}, "high"},
		{[]string{"none", "minimal", "low", "medium", "HIGH", "max"}, "HIGH"},
		{[]string{"low", "medium"}, "medium"},
		{[]string{"low", "max"}, "max"},
	} {
		got := Resolve("openai/gpt-zz-test-model", Input{X6Efforts: c.efforts, X6Known: true})
		if got.DefaultEffort != c.want {
			t.Fatalf("%v: default %q, want %q", c.efforts, got.DefaultEffort, c.want)
		}
	}
	if got := fallbackEffort([]string{"low", "high", "max"}); got != "high" {
		t.Fatalf("fallbackEffort %q", got)
	}
	// a probe's own default wins
	got := Resolve("openai/gpt-zz-test-model", Input{Probe: &Fact{Efforts: []string{"low", "high", "max"}, DefaultEffort: "max"}})
	if got.DefaultEffort != "max" {
		t.Fatalf("probe default %q", got.DefaultEffort)
	}
}
