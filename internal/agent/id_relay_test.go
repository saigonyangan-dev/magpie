//go:build relayonly

package agent

import "testing"

func TestRelayAgentMarkerIsItsOwn(t *testing.T) {
	if magpieID == "magpie" || magpieID == "" {
		t.Fatal(magpieID)
	}
	if productWord() == "magpie" || viaPhrase() == "via magpie" {
		t.Fatalf("%s %s", productWord(), viaPhrase())
	}
	if productWord() != "Relay Launcher" || viaPhrase() != "via Relay Launcher" {
		t.Fatalf("%s %s", productWord(), viaPhrase())
	}
}
