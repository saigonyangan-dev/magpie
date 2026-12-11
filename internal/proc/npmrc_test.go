package proc

import (
	"path/filepath"
	"testing"
)

func TestNpmrcPrefix(t *testing.T) {
	home := t.TempDir()
	abs := filepath.Join(home, "npm-global")
	t.Setenv("NPMRC_TEST_DIR", abs)
	for in, want := range map[string]string{
		"prefix=" + abs + "\n":                  abs,
		"registry=x\n prefix = \"" + abs + "\"": abs,
		"prefix=~/npm-global":                   abs,
		"prefix=${NPMRC_TEST_DIR}":              abs,
		"prefix=relative/dir":                   "",
		"cache=" + abs:                          "",
		"prefix=/old/place\nprefix=" + abs:      abs,
	} {
		if got := npmrcPrefix([]byte(in), home); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
