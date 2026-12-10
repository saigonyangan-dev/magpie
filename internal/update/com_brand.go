//go:build !relayonly

package update

import (
	"os"
	"path/filepath"
	"strings"
)

const ComEnv = "MAGPIE_COM"
const comName = "magpie.com"
const comMagic = "\x00magpie-com-target"

func comLabel() string { return "magpie" }
func comTemp() string  { return ".magpie-com-*" }

func comOwner(exe string) bool {
	if strings.EqualFold(filepath.Base(exe), "magpie.exe") {
		return true
	}
	st, err := os.Stat(filepath.Join(filepath.Dir(exe), "magpie.exe"))
	return err != nil || st.IsDir()
}
