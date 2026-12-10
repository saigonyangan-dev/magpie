package provider

import (
	"os"
	"strings"
	"testing"
)

// The X6 relay is a fixed endpoint. Chat and Responses are asked under
// /v1; Anthropic's base is the host, and the gateway joins /v1/messages
// (pathOf, anthropicBase), so the relay sees .../v1/messages.
func TestX6RelayPreset(t *testing.T) {
	var got PresetDef
	var found bool
	n := 0
	for _, p := range Presets() {
		n++
		if p.ID == "x6-relay" {
			got, found = p, true
		}
	}
	if !found {
		t.Fatal("x6-relay is not in Presets()")
	}
	if got.Name != "X6 Relay" || got.Kind != KindRelay || got.Icon != "x6" {
		t.Fatalf("preset identity: %+v", got)
	}
	if got.Chat != "https://api.x6.ai/v1" || got.Responses != "https://api.x6.ai/v1" || got.Anthropic != "https://api.x6.ai" {
		t.Fatalf("endpoints: chat %s responses %s anthropic %s", got.Chat, got.Responses, got.Anthropic)
	}
	p := Provider{Chat: got.Chat, Responses: got.Responses, Anthropic: got.Anthropic}
	if u := p.Base(Chat) + "/chat/completions"; u != "https://api.x6.ai/v1/chat/completions" {
		t.Fatalf("chat url %s", u)
	}
	if u := p.Base(Responses) + "/responses"; u != "https://api.x6.ai/v1/responses" {
		t.Fatalf("responses url %s", u)
	}
	if u := p.Base(Anthropic) + "/v1/messages"; u != "https://api.x6.ai/v1/messages" {
		t.Fatalf("anthropic url %s", u)
	}
	b, err := os.ReadFile("../gui/assets/icons/x6.svg")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "currentColor") {
		t.Fatal("icons/x6.svg is not a one-tone mask")
	}
	if relayPresetOnly() {
		if n != 1 || Presets()[0].ID != "x6-relay" {
			t.Fatalf("relayonly build listed %d presets, want only x6-relay", n)
		}
		return
	}
	if n < 2 {
		t.Fatal("without -tags relayonly the full preset list should be kept")
	}
}
