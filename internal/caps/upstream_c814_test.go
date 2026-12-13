package caps

import (
	"strings"
	"testing"
)

// Chatwoot #814: gpt-6.3-astra goes to x6 on Chat first (WorkBuddy's chat
// calls all worked; its translated Responses calls failed intermittently),
// with Responses and Messages as fallbacks.
func TestGPT63AstraPrefersChat(t *testing.T) {
	if err := installBundled(); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"gpt-6.3-astra", "openai/gpt-6.3-astra-discount", "GPT-6.3-Astra-default"} {
		if got := strings.Join(Upstream(id), ","); got != "chat,responses,anthropic" {
			t.Fatalf("%s upstream order %q", id, got)
		}
	}
}
