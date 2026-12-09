package gateway

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestApplyListedEffortUsesTheVendorsLevels(t *testing.T) {
	body := []byte(`{"model":"deepseek/deepseek-flash-discount","max_tokens":64,"thinking":{"type":"enabled","budget_tokens":24000},"output_config":{"effort":"medium"},"messages":[{"role":"user","content":"hi"}]}`)
	params := []string{"max_tokens", "reasoning_effort"}
	got := string(applyListedEffort(provider.Chat, body, params, []string{"low", "high", "max"}, true))
	if !strings.Contains(got, `"reasoning_effort":"high"`) {
		t.Fatalf("medium was not fitted to high: %s", got)
	}
	exact := []byte(`{"output_config":{"effort":"low"},"messages":[]}`)
	if got := string(applyListedEffort(provider.Chat, exact, params, []string{"low", "high", "max"}, true)); !strings.Contains(got, `"reasoning_effort":"low"`) {
		t.Fatalf("low: %s", got)
	}
	none := []byte(`{"output_config":{"effort":"high"}}`)
	if got := string(applyListedEffort(provider.Chat, none, params, nil, true)); strings.Contains(got, "reasoning_effort") {
		t.Fatalf("a model with no levels kept an effort: %s", got)
	}
	untouched := string(applyListedEffort(provider.Chat, exact, []string{"max_tokens"}, []string{"low"}, true))
	if strings.Contains(untouched, "reasoning_effort") {
		t.Fatalf("a model that doesn't list reasoning_effort was given one: %s", untouched)
	}
}

// A request that goes out on Anthropic's messages API keeps its effort in
// output_config.effort (or a thinking budget); X6's Claude models refused
// the extra reasoning_effort a relay's list put on it ("reasoning_effort:
// Extra inputs are not permitted", #400).
func TestApplyListedEffortStaysOffAnthropic(t *testing.T) {
	body := []byte(`{"model":"anthropic/claude-fable-5-2-discount","max_tokens":64,"thinking":{"type":"adaptive"},"output_config":{"effort":"medium"},"messages":[{"role":"user","content":"hi"}]}`)
	params := []string{"max_tokens", "reasoning_effort", "thinking"}
	got := applyListedEffort(provider.Anthropic, body, params, []string{"low", "medium", "high"}, true)
	if string(got) != string(body) {
		t.Fatalf("an Anthropic body changed: %s", got)
	}
	chat := applyListedEffort(provider.Chat, body, params, []string{"low", "medium", "high"}, true)
	if !strings.Contains(string(chat), `"reasoning_effort":"medium"`) {
		t.Fatalf("the Chat copy was not made: %s", chat)
	}
}

func TestFitListedParams(t *testing.T) {
	body := []byte(`{"model":"x6-relay/deepseek/deepseek-flash-discount","temperature":0.2,"max_completion_tokens":100,"messages":[{"role":"developer","content":"rules"},{"role":"user","content":"hi"}]}`)
	got := string(fitListedParams("deepseek/deepseek-flash-discount", body, []string{"max_tokens", "tools", "tool_choice"}))
	if strings.Contains(got, "temperature") || strings.Contains(got, "max_completion_tokens") {
		t.Fatalf("unsupported fields stayed: %s", got)
	}
	if !strings.Contains(got, `"max_tokens":100`) || !strings.Contains(got, `"role":"system"`) {
		t.Fatalf("rewrite: %s", got)
	}
	openai := string(fitListedParams("openai/gpt-6.2-sol-discount", body, []string{"max_tokens", "temperature"}))
	if !strings.Contains(openai, `"role":"developer"`) || !strings.Contains(openai, "temperature") {
		t.Fatalf("openai request changed: %s", openai)
	}
}
