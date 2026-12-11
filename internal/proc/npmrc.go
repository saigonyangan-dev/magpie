package proc

import (
	"os"
	"path/filepath"
	"strings"
)

// npmrcPrefix is the prefix an .npmrc's lines (b) set, with ~ as home and
// ${VAR} from the environment; "" when it sets no absolute one. As in npm,
// the last prefix= line is the one that counts.
func npmrcPrefix(b []byte, home string) string {
	v, found := "", false
	for _, line := range strings.Split(string(b), "\n") {
		k, val, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == "prefix" {
			v, found = val, true
		}
	}
	if !found {
		return ""
	}
	v = os.ExpandEnv(strings.Trim(strings.TrimSpace(v), `"'`))
	if strings.HasPrefix(v, "~/") || strings.HasPrefix(v, `~\`) {
		v = filepath.Join(home, v[2:])
	}
	if filepath.IsAbs(v) {
		return filepath.Clean(v)
	}
	return ""
}
