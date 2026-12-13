//go:build relayonly

package cli

import (
	"log"
	"os"
	"strings"
	"sync"

	"github.com/yetone/magpie/internal/lazyre"
)

// magpieWord is the product name as a person would read it. A relay build
// says Relay Launcher instead, except the About attribution, which is not
// printed by the terminal.
var magpieWord = lazyre.New(`(?i)magpie`)

// visibleURL is a web address or the name. An address in the
// saigonyangan-dev/magpie repository (the rules feed, update downloads) is
// kept as it is: it is where a request really goes, and "RelayLauncher" in
// it named a repository that does not exist (deep test 2026-12-13: the log
// said .../saigonyangan-dev/RelayLauncher/... while magpie was fetched).
// Any other address is rewritten as before (help's http://magpie.lan:3425).
var visibleURL = lazyre.New(`(?i)https?://[^\s"'<>]+|magpie`)

// keptRepo is the repository whose addresses are printed as they are.
const keptRepo = "saigonyangan-dev/magpie"

func rewriteVisible(s string) string {
	if !magpieWord.MatchString(s) {
		return s
	}
	if strings.Contains(s, "Built on magpie (MIT)") || strings.Contains(s, "基于 magpie（MIT）") {
		return s
	}
	s = strings.ReplaceAll(s, "usemagpie.ai", "x6.ai")
	s = strings.ReplaceAll(s, "github.com/yetone/magpie", "x6.ai")
	s = strings.ReplaceAll(s, ".config/magpie", ".config/relay-launcher")
	s = strings.ReplaceAll(s, `.config\magpie`, `.config\relay-launcher`)
	return visibleURL.Regexp().ReplaceAllStringFunc(s, func(m string) string {
		if len(m) > 6 && strings.EqualFold(m[:4], "http") {
			if strings.Contains(strings.ToLower(m), keptRepo) {
				return m
			}
			return magpieWord.ReplaceAllString(m, "RelayLauncher")
		}
		return "RelayLauncher"
	})
}

// urlCut moves cut back to the start of a web address that runs up to it,
// so the address is rewritten (kept) whole with the next read.
func urlCut(hold []byte, cut int) int {
	i := strings.LastIndex(strings.ToLower(string(hold[:cut])), "http")
	if i < 0 || cut-i > 2048 || strings.ContainsAny(string(hold[i:cut]), " \t\r\n\"'<>") {
		return cut
	}
	return i
}

// pump copies r to w, rewriting the product name. A real run's stdout is a
// pipe so every print, help text included, is rewritten in one place.
func pump(r, w *os.File) {
	buf := make([]byte, 8192)
	var hold []byte
	for {
		n, err := r.Read(buf)
		if n > 0 {
			hold = append(hold, buf[:n]...)
			cut := len(hold)
			// a read that ends a line is written whole; else the tail is
			// held back so a name or address cut by the read is not split
			if err == nil && cut > 8 && hold[cut-1] != '\n' {
				cut = urlCut(hold, cut-8)
			}
			if cut > 0 {
				_, _ = w.Write([]byte(rewriteVisible(string(hold[:cut]))))
				hold = append([]byte(nil), hold[cut:]...)
			}
		}
		if err != nil {
			if len(hold) > 0 {
				_, _ = w.Write([]byte(rewriteVisible(string(hold))))
			}
			return
		}
	}
}

var (
	visOutW, visErrW *os.File
	visOutDone       = make(chan struct{})
	visErrDone       = make(chan struct{})
	visOnce          sync.Once
)

func flushVisible() {
	visOnce.Do(func() {
		if visOutW != nil {
			_ = visOutW.Close()
			<-visOutDone
		}
		if visErrW != nil {
			_ = visErrW.Close()
			<-visErrDone
		}
	})
}

func init() {
	if strings.HasSuffix(os.Args[0], ".test") {
		close(visOutDone)
		close(visErrDone)
		return
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		close(visOutDone)
		close(visErrDone)
		return
	}
	errR, errW, err2 := os.Pipe()
	if err2 != nil {
		close(visOutDone)
		close(visErrDone)
		return
	}
	realOut, realErr := os.Stdout, os.Stderr
	visOutW, visErrW = outW, errW
	os.Stdout, os.Stderr = outW, errW
	log.SetOutput(os.Stderr)
	go func() { pump(outR, realOut); close(visOutDone) }()
	go func() { pump(errR, realErr); close(visErrDone) }()
}
