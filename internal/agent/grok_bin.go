package agent

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/yetone/magpie/internal/proc"
)

// grokNPM is Grok Build's npm package (npm install -g @xai-official/grok,
// published by xAI's xai-security, bin grok), besides its install.sh and
// install.ps1 and Homebrew's grok-build cask.
const grokNPM = "@xai-official/grok"

// grokOtherBin is Grok Build's CLI where cliBin's own places (GROK_HOME,
// Homebrew's, ~/.grok/bin) don't have it, "" for another agent or when it
// isn't found:
//
//   - $GROK_BIN_DIR, where install.sh and install.ps1 put it when set;
//   - a grok on PATH or in a user's tool folders (proc.FindTools) that is
//     Grok Build's: npm's link into @xai-official/grok or its .cmd shim
//     naming it, or a link into a Grok home (~/.grok/bin, ~/.grok/downloads).
//
// Any other grok is passed over: Homebrew's grok formula is an unrelated
// pattern matcher, and the community's grok-dev (superagent-ai/grok-cli)
// also installs a grok command and writes ~/.grok.
func grokOtherBin(id string) string {
	if id != "grok" {
		return ""
	}
	if d := os.Getenv("GROK_BIN_DIR"); filepath.IsAbs(d) {
		for _, n := range []string{exe("grok"), "grok"} {
			if bin := filepath.Join(d, n); isFile(bin) {
				return bin
			}
		}
	}
	for _, bin := range proc.FindTools("grok") {
		if grokBuildsBin(bin) {
			if abs, err := filepath.Abs(bin); err == nil {
				bin = abs
			}
			return bin
		}
	}
	return ""
}

// grokBuildsBin reports whether bin, a grok command found on PATH, is
// Grok Build's own (grokOtherBin).
func grokBuildsBin(bin string) bool {
	real, err := proc.RealPath(bin)
	if err != nil {
		real = bin
	}
	r := strings.ToLower(filepath.ToSlash(real))
	if strings.Contains(r, "/node_modules/"+grokNPM+"/") || strings.Contains(r, "/node_modules/"+grokNPM+"-") {
		return true
	}
	if strings.Contains(r, "/.grok/bin/") || strings.Contains(r, "/.grok/downloads/") {
		return true
	}
	return shimNames(bin, grokNPM)
}
