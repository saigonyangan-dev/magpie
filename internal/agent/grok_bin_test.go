//go:build !windows

package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yetone/magpie/internal/proc"
	"github.com/yetone/magpie/internal/testenv"
)

// Grok Build installed with npm (npm install -g @xai-official/grok) or by
// its installer into $GROK_BIN_DIR has no ~/.grok/bin/grok: the card read
// 未安装 and 打开 said command not found. A grok of npm's package is
// Grok Build's; Homebrew's grok formula (a pattern matcher) and the
// community's grok-dev, which also install a grok command, are not.
func TestGrokFoundFromNPMAndGrokBinDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GROK_HOME", "")
	t.Setenv("GROK_BIN_DIR", "")
	other := t.TempDir()
	prefix := t.TempDir()
	t.Setenv("PATH", other+string(os.PathListSeparator)+filepath.Join(prefix, "bin"))
	proc.Forget()
	t.Cleanup(proc.Forget)
	a := &Agent{ID: "grok"}

	// another program's grok first on PATH, and grok-dev's in npm's prefix
	testenv.Program(t, filepath.Join(other, "grok"), "#!/bin/sh\necho regex\n")
	dev := filepath.Join(prefix, "lib", "node_modules", "grok-dev", "dist", "index.js")
	testenv.Program(t, dev, "#!/usr/bin/env node\n")
	os.MkdirAll(filepath.Join(prefix, "bin"), 0o755)
	if err := os.Symlink(dev, filepath.Join(prefix, "bin", "grok")); err != nil {
		t.Fatal(err)
	}
	proc.Forget()
	if bin := a.BinPath(); bin != "" {
		t.Fatalf("another program's grok taken for Grok Build: %s", bin)
	}

	// npm's link into @xai-official/grok
	os.Remove(filepath.Join(prefix, "bin", "grok"))
	own := filepath.Join(prefix, "lib", "node_modules", "@xai-official", "grok", "bin", "grok")
	testenv.Program(t, own, "#!/bin/sh\necho 1.0.112\n")
	if err := os.Symlink(own, filepath.Join(prefix, "bin", "grok")); err != nil {
		t.Fatal(err)
	}
	proc.Forget()
	if bin := a.BinPath(); bin != filepath.Join(prefix, "bin", "grok") {
		t.Fatalf("npm's Grok Build not found past another grok on PATH: %q", bin)
	}

	// the installer's GROK_BIN_DIR
	os.Remove(filepath.Join(prefix, "bin", "grok"))
	dir := filepath.Join(t.TempDir(), "tools")
	testenv.Program(t, filepath.Join(dir, "grok"), "#!/bin/sh\necho 1.0.112\n")
	t.Setenv("GROK_BIN_DIR", dir)
	proc.Forget()
	if bin := a.BinPath(); bin != filepath.Join(dir, "grok") {
		t.Fatalf("GROK_BIN_DIR's grok not found: %q", bin)
	}
}
