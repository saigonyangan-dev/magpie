package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/proc"
)

// ZCodeProgram is Zhipu's ZCode app here, "" when it isn't installed: the
// one lookup both its main screen card and its 打开 button use, so the
// card never says installed while opening fails. A data folder
// (~/.zcode) is no sign of it. The places, in order:
//   - its installer's defaults: %LOCALAPPDATA%\Programs\ZCode\ZCode.exe,
//     /Applications/ZCode.app, ~/Applications/ZCode.app;
//   - on Windows, ZCode\ZCode.exe under each app folder, then the folders
//     Windows' list of installed programs gives for "ZCode" (a folder the
//     user picked);
//   - on a Mac, ZCode.app in the app folders (one level down too), then
//     where Spotlight has a bundle named ZCode.app.
//
// A Windows answer is the exe, a Mac one the bundle.
func ZCodeProgram() string {
	for _, p := range ZCodePlaces() {
		if isFile(p) {
			return zcodeBundleOf(p)
		}
	}
	if restartOnWindows {
		for _, dir := range appFolders() {
			if exe := filepath.Join(dir, "ZCode", "ZCode.exe"); isFile(exe) {
				return exe
			}
		}
		for _, dir := range uninstallLookup(func(display string) bool { return uninstallNameIs(display, "zcode") }) {
			if exe := filepath.Join(dir, "ZCode.exe"); isFile(exe) {
				return exe
			}
		}
	}
	if restartOnMac {
		bundles := inAppFolders(appFolders(), "ZCode.app")
		bundles = append(bundles, zcodeSpotlight()...)
		for _, bundle := range bundles {
			if st, err := os.Stat(bundle); err == nil && st.IsDir() && !inTrash(bundle) {
				return bundle
			}
		}
	}
	return ""
}

// ZCodePlaces are the installers' default places of ZCode's program, on
// either system: the Windows exe and the Mac bundle's executable.
func ZCodePlaces() []string {
	var out []string
	if local := appdir.Getenv("LOCALAPPDATA"); local != "" {
		out = append(out, filepath.Join(local, "Programs", "ZCode", "ZCode.exe"))
	}
	out = append(out, "/Applications/ZCode.app/Contents/MacOS/ZCode")
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		out = append(out, filepath.Join(home, "Applications", "ZCode.app", "Contents", "MacOS", "ZCode"))
	}
	return out
}

// zcodeBundleOf is the .app bundle a Mac executable p is in, p itself
// when it is in none (an exe).
func zcodeBundleOf(p string) string {
	if i := strings.Index(p, ".app/Contents/MacOS/"); i >= 0 {
		return p[:i+len(".app")]
	}
	return p
}

// openZCode opens the program ZCodeProgram finds.
func openZCode(ctx context.Context) error {
	p := ZCodeProgram()
	switch {
	case p == "":
		return fmt.Errorf("zcode is not installed")
	case strings.HasSuffix(strings.ToLower(p), ".exe"):
		return winLaunch(winProc{image: p})
	default:
		return appOpen(ctx, p)
	}
}

// zcodeSpotlight are the bundles named ZCode.app Spotlight has: ZCode has
// no bundle id magpie knows, so its name finds it. As spotlightKept: the
// first ask is waited for, once for every caller, and later ones answer
// from the kept list at once, asking again in the background when it is
// older than spotlightFresh. A failed ask (a timeout) keeps the list
// before it and is tried again after zcodeRetry, not taken as no ZCode
// for spotlightFresh. A bundle on another volume (/Volumes/…, a disk
// image or a drive that comes and goes) isn't taken. nil off a Mac and in
// a test sandbox.
var zcodeSpotlight = func() []string {
	if runtime.GOOS != "darwin" || os.Getenv(spotlightSandbox) != "" {
		return nil
	}
	zcodeFound.Lock()
	if zcodeFound.asked {
		if time.Since(zcodeFound.at) >= zcodeFound.fresh && !zcodeFound.asking {
			zcodeFound.asking = true
			go zcodeRefresh()
		}
		paths := zcodeFound.paths
		zcodeFound.Unlock()
		return paths
	}
	if !zcodeFound.asking {
		zcodeFound.asking = true
		zcodeFound.settled = make(chan struct{})
		go zcodeRefresh()
	}
	settled := zcodeFound.settled
	zcodeFound.Unlock()
	<-settled
	zcodeFound.Lock()
	defer zcodeFound.Unlock()
	return zcodeFound.paths
}

// zcodeRetry is how soon a failed Spotlight ask for ZCode is tried again.
const zcodeRetry = 30 * time.Second

// zcodeAsk asks Spotlight for bundles named ZCode.app; ok is false when
// mdfind failed or timed out. A var for tests.
var zcodeAsk = func() (paths []string, ok bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := proc.CommandContext(ctx, "mdfind", `kMDItemFSName == "ZCode.app"`).Output()
	if err != nil {
		return nil, false
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasSuffix(line, "/ZCode.app") && !inTrash(line) && !strings.HasPrefix(line, "/Volumes/") {
			paths = append(paths, line)
		}
	}
	return paths, true
}

// zcodeRefresh asks Spotlight and keeps the answer.
func zcodeRefresh() {
	paths, ok := zcodeAsk()
	zcodeFound.Lock()
	defer zcodeFound.Unlock()
	zcodeFound.at = time.Now()
	if ok {
		zcodeFound.paths, zcodeFound.fresh = paths, spotlightFresh
	} else {
		zcodeFound.fresh = zcodeRetry
	}
	zcodeFound.asked = true
	zcodeFound.asking = false
	if zcodeFound.settled != nil {
		close(zcodeFound.settled)
		zcodeFound.settled = nil
	}
}

var zcodeFound struct {
	sync.Mutex
	paths   []string
	at      time.Time
	fresh   time.Duration
	asked   bool
	asking  bool
	settled chan struct{}
}
