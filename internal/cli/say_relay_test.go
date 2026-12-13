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

// Web addresses are where requests really go: the rules feed lives in the
// saigonyangan-dev/magpie repository, and a log that said
// .../saigonyangan-dev/RelayLauncher/... pointed at a 404.
func TestRelayKeepsMagpieInURLs(t *testing.T) {
	const u = "https://raw.githubusercontent.com/saigonyangan-dev/magpie/cursor/relay-launcher-82fa/rules/relay-rules.json"
	got := rewriteVisible("rules: revision 2026-12-13.1 from primary " + u + "\nmagpie gateway on http://127.0.0.1:3426")
	if !strings.Contains(got, u) {
		t.Fatalf("URL rewritten: %s", got)
	}
	if !strings.Contains(got, "RelayLauncher gateway") || strings.Count(strings.ToLower(got), "magpie") != 1 {
		t.Fatalf("name outside the URL: %s", got)
	}
	if got := rewriteVisible("see https://github.com/yetone/magpie/issues"); strings.Contains(strings.ToLower(got), "magpie") {
		t.Fatalf("upstream address kept: %s", got)
	}
	// only the repository's own addresses keep the name
	for _, s := range []string{"like http://magpie.lan:3425", "GET http://127.0.0.1:3425/v1/magpie/quotas", "https://usemagpie.ai"} {
		if got := rewriteVisible(s); strings.Contains(strings.ToLower(got), "magpie") {
			t.Fatalf("other address kept the name: %s", got)
		}
	}
	const rel = "https://github.com/saigonyangan-dev/magpie/releases/download/relay-v0.1.29/manifest.json"
	if got := rewriteVisible("update: " + rel); !strings.Contains(got, rel) {
		t.Fatalf("release address rewritten: %s", got)
	}
	// a read that stops inside an address holds the address back whole
	b := []byte("from primary " + u[:40])
	if c := urlCut(b, len(b)-8); c != len("from primary ") {
		t.Fatalf("cut %d", c)
	}
	b = []byte("from magpie and more text")
	if c := urlCut(b, len(b)-8); c != len(b)-8 {
		t.Fatalf("cut %d", c)
	}
}
