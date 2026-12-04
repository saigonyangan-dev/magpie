//go:build relayonly

package agent

import (
	"strings"
	"testing"
)

func TestRelayOpenCodePluginNamesItsProvider(t *testing.T) {
	src := openCodePluginFor(magpieProviderJSONAt("opencode", "opencode", "http://127.0.0.1:1"))
	if !strings.Contains(src, `"id":"relay-launcher"`) {
		t.Fatal("plugin payload has no relay provider id")
	}
	if !strings.Contains(src, `const ID = "relay-launcher"`) || strings.Contains(src, "__ID__") {
		t.Fatal("plugin does not name the relay provider")
	}
}
