package gateway

import (
	"strings"
	"testing"
)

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
