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
	return magpieWord.ReplaceAllString(s, "RelayLauncher")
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
			if err == nil && cut > 8 {
				cut -= 8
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
