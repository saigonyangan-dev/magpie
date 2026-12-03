//go:build relayonly

package gui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRelayVisibleCheck(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	script := filepath.Join(root, "build", "check-relay-visible.mjs")
	cmd := exec.Command("node", script)
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	t.Log(string(out))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(script); err != nil {
		t.Fatal(err)
	}
}
