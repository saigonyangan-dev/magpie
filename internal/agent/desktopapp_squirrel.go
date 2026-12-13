package agent

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yetone/magpie/internal/appdir"
)

// squirrelExe is the launcher of a desktop app a Squirrel.Windows
// installer put in place, "" when there is none: %LOCALAPPDATA%\<squirrel>
// (Factory's per-user install, %LOCALAPPDATA%\Factory\factory-desktop.exe),
// else that launcher in the folder Windows' list of installed programs
// gives for the entry named exactly app.uninstall. The launcher is the
// small program in the install's root that starts the newest
// app-<version>\ copy, as the Start menu's shortcut does: never Update.exe
// (Squirrel's updater, which the entry's UninstallString names) and never
// one app-<version> folder's copy, which the next update removes.
func (app desktopApp) squirrelExe() string {
	if app.squirrel == "" {
		return ""
	}
	name := filepath.Base(app.squirrel)
	if local := appdir.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
		if exe := filepath.Join(local, app.squirrel); isFile(exe) {
			return exe
		}
	}
	if app.uninstall == "" {
		return ""
	}
	for _, dir := range uninstallLookup(func(display string) bool {
		return strings.EqualFold(strings.TrimSpace(display), app.uninstall)
	}) {
		if exe := filepath.Join(dir, name); isFile(exe) {
			return exe
		}
	}
	return ""
}

// squirrelVersion is the newest app-<version> folder beside the Squirrel
// launcher (squirrelExe), "" when there is none.
func (app desktopApp) squirrelVersion() string {
	exe := app.squirrelExe()
	if exe == "" {
		return ""
	}
	es, err := os.ReadDir(filepath.Dir(exe))
	if err != nil {
		return ""
	}
	var vs []string
	for _, e := range es {
		v, ok := strings.CutPrefix(e.Name(), "app-")
		if e.IsDir() && ok && v != "" && isFile(filepath.Join(filepath.Dir(exe), e.Name(), filepath.Base(exe))) {
			vs = append(vs, v)
		}
	}
	if len(vs) == 0 {
		return ""
	}
	slices.SortFunc(vs, func(a, b string) int {
		switch {
		case Newer(a, b):
			return -1
		case Newer(b, a):
			return 1
		}
		return 0
	})
	return vs[0]
}
