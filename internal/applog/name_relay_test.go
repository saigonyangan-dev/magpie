//go:build relayonly

package applog

import "testing"

func TestRelayLogNamesTheLauncher(t *testing.T) {
	if startedName() != "Relay Launcher" {
		t.Fatal(startedName())
	}
}
