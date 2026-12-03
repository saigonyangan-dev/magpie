//go:build relayonly

package settings

import "testing"

func TestRelayPortStaysOffMagpie(t *testing.T) {
	if DefaultPort == 3425 {
		t.Fatal(DefaultPort)
	}
	t.Setenv("MAGPIE_ADDR", "127.0.0.1:3425")
	t.Setenv("RELAY_LAUNCHER_ADDR", "")
	if got := GatewayAddr(); got == "127.0.0.1:3425" {
		t.Fatal("MAGPIE_ADDR moved the relay gateway")
	}
	t.Setenv("RELAY_LAUNCHER_ADDR", "127.0.0.1:3499")
	if got := GatewayAddr(); got != "127.0.0.1:3499" {
		t.Fatal(got)
	}
}
