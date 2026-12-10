package relayhome

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func specByID(t *testing.T, id string) Spec {
	t.Helper()
	for _, s := range Specs() {
		if s.ID == id {
			return s
		}
	}
	t.Fatalf("no spec %s", id)
	return Spec{}
}

func emptyHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GROK_HOME", "")
	t.Setenv("QODERCN_CONFIG_DIR", "")
	t.Setenv("PATH", t.TempDir())
	return home
}

// The config.toml that connecting writes is not Grok Build's program: a
// machine with the config alone shows the card as not installed, with its
// download, never Connected with nothing to open.
func TestGrokConfigAloneIsNotInstalled(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix layout")
	}
	home := emptyHome(t)
	if err := os.MkdirAll(filepath.Join(home, ".grok"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".grok", "config.toml"), []byte("[models]\ndefault = \"magpie/x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := cardFor(specByID(t, "grok"))
	if c.Installed || c.Wired {
		t.Fatalf("config alone: installed=%v wired=%v", c.Installed, c.Wired)
	}
	if c.Download == "" {
		t.Error("no download offered")
	}
	bin := filepath.Join(home, ".grok", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 0.1.0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if c := cardFor(specByID(t, "grok")); !c.Installed {
		t.Error("~/.grok/bin/grok is the program, the card says not installed")
	}
}

// The card is Qoder CN CLI: ~/.qoder-cn with the desktop app's status file
// and no qoderclicn is not it installed (杨总 12-10: shown Connected with
// no CLI, Open said command not found).
func TestQoderCNFolderIsNotTheCLI(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix layout")
	}
	home := emptyHome(t)
	if c := cardFor(specByID(t, "qoder-cn")); c.Installed {
		t.Fatal("nothing here, card installed")
	}
	dir := filepath.Join(home, ".qoder-cn")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".qoder-app-status.json"), []byte(`{"version":"0.6.6"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if c := cardFor(specByID(t, "qoder-cn")); c.Installed {
		t.Error("~/.qoder-cn without qoderclicn, card says installed")
	}
}

// Opening a CLI card with no program says so, not the desktop-only line.
func TestNoCommandIsNotTheDesktopOnlyLine(t *testing.T) {
	for _, bin := range []string{"", "hermes"} {
		msg := ErrNoCommand("Grok Build CLI", bin).Error()
		if strings.Contains(msg, "only for the desktop app") || !strings.Contains(msg, "command not found") || !strings.Contains(msg, "Grok Build CLI") {
			t.Errorf("%q", msg)
		}
	}
}

// Every card says whether it is a CLI or a desktop app.
func TestEveryCardHasAKind(t *testing.T) {
	apps := map[string]bool{"codex-app": true, "claude-desktop": true, "antigravity": true, "workbuddy": true, "dsh": true, "cherrystudio": true, "zcode": true}
	for _, s := range Specs() {
		want := "cli"
		if apps[s.ID] {
			want = "app"
		}
		if s.Kind != want {
			t.Errorf("%s kind %q, want %q", s.ID, s.Kind, want)
		}
	}
}
