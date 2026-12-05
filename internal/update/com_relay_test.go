//go:build relayonly

package update

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelayCompanionIsNotMagpie(t *testing.T) {
	if comName != "RelayLauncher.com" || strings.Contains(strings.ToLower(comName), "magpie") {
		t.Fatal(comName)
	}
	b, err := os.ReadFile(filepath.Join("launcher", "trailer_relay.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), strings.TrimPrefix(comMagic, "\x00")) || strings.Contains(comMagic, "magpie") {
		t.Fatal(comMagic)
	}
}
