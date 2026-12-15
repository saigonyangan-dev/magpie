package gateway

import (
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/provider"
)

func TestModelUpstreamOrderIsIndependentOfTheAgent(t *testing.T) {
	prev := upstreamOrder
	upstreamOrder = func(model string) []provider.Protocol {
		if strings.Contains(model, "argon") {
			return []provider.Protocol{provider.Responses}
		}
		if strings.Contains(model, "claude") {
			return []provider.Protocol{provider.Anthropic, provider.Chat}
		}
		return nil
	}
	t.Cleanup(func() { upstreamOrder = prev })
	p := provider.Provider{
		ID: "x6-relay", Chat: "https://api.x6.ai/v1", Responses: "https://api.x6.ai/v1", Anthropic: "https://api.x6.ai",
	}
	s := New()
	if got := s.usable(p, "google/gemini-4-argon-default"); len(got) != 1 || got[0] != provider.Responses {
		t.Fatalf("argon %v", got)
	}
	if got := s.usable(p, "anthropic/claude-haiku-5-5-discount"); len(got) < 1 || got[0] != provider.Anthropic {
		t.Fatalf("claude %v", got)
	}
	if !preferredElsewhere("google/gemini-4-argon-default", provider.Chat, false) {
		t.Fatal("a chat client was left on chat for a Responses model")
	}
	if preferredElsewhere("anthropic/claude-haiku-5-5-discount", provider.Anthropic, false) {
		t.Fatal("Claude was moved off Messages")
	}
}
