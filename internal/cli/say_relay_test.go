//go:build relayonly

package cli

import "strings"
import "testing"

func TestRelayHelpDropsMagpie(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"provider", "--help"}, {"agent", "--help"}, {"version", "--help"}} {
		got := rewriteVisible(helpFor(args))
		if strings.Contains(strings.ToLower(got), "magpie") {
			t.Fatalf("%v still says magpie:\n%s", args, got)
		}
		if !strings.Contains(got, "RelayLauncher") {
			t.Fatalf("%v: %s", args, got)
		}
	}
	if got := rewriteVisible("Built on magpie (MIT), © yetone."); !strings.Contains(got, "magpie") {
		t.Fatal(got)
	}
}
