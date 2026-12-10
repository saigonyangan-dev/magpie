package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/yetone/magpie/internal/proc"
)

// OpenInstalledApp opens the desktop app for id. Codex uses OpenCodexApp
// where that app is installed. ZCode and WorkBuddy have no desktopApp
// entry, so they are opened from the places their main screen cards count
// them installed by (openZCode, openWorkBuddy). Other apps are started from
// the folder their installer registered, the same places HasApp looks. It
// does not change any config.
func OpenInstalledApp(ctx context.Context, id string) error {
	if id == "codex" && CodexAppInstalled() {
		return OpenCodexApp(ctx)
	}
	if id == "zcode" {
		return openZCode(ctx)
	}
	if id == "workbuddy" || id == "workbuddy-ai" {
		return openWorkBuddy(ctx, id)
	}
	app, ok := desktopApps[id]
	if !ok {
		return fmt.Errorf("%s has no desktop app this launcher opens", id)
	}
	var last error
	for _, b := range app.builds() {
		if !b.installed() {
			continue
		}
		if err := openDesktopBuild(ctx, b); err != nil {
			last = err
			continue
		}
		return nil
	}
	if last != nil {
		return last
	}
	return fmt.Errorf("%s is not installed", id)
}

// openZCode opens Zhipu's ZCode app: on Windows its per-user installer's
// %LOCALAPPDATA%\Programs\ZCode\ZCode.exe, on a Mac ZCode.app in an app
// folder, the same places relayhome's card counts it installed (it has no
// bundle id there, so the app's name is what finds it).
func openZCode(ctx context.Context) error {
	if restartOnWindows {
		for _, dir := range appFolders() {
			if exe := filepath.Join(dir, "ZCode", "ZCode.exe"); isFile(exe) {
				return winLaunch(winProc{image: exe})
			}
		}
	}
	if restartOnMac {
		for _, bundle := range inAppFolders(appFolders(), "ZCode.app") {
			if st, err := os.Stat(bundle); err == nil && st.IsDir() {
				return appOpen(ctx, bundle)
			}
		}
	}
	return fmt.Errorf("zcode is not installed")
}

// openWorkBuddy opens one of WorkBuddy's builds: on Windows WorkBuddy 5.6
// where its installer puts it (%LOCALAPPDATA%\Programs\WorkBuddy, or
// C:\Program Files\WorkBuddy), on a Mac its own bundle by id. WorkBuddy
// AI's Windows build isn't known (as in apprestart), so it opens on a Mac
// only.
func openWorkBuddy(ctx context.Context, id string) error {
	app := workbuddyApp
	if id == "workbuddy-ai" {
		app = workbuddyAIApp
	}
	if restartOnMac {
		for _, bundle := range macBundles(app) {
			if info, ok := bundleInfo(bundle); ok && info.hasID && info.id == app.id {
				return appOpen(ctx, bundle)
			}
		}
	}
	if restartOnWindows && id == "workbuddy" {
		var exes []string
		for _, dir := range appFolders() {
			exes = append(exes, filepath.Join(dir, "WorkBuddy", "WorkBuddy.exe"))
		}
		if pf := os.Getenv("ProgramFiles"); pf != "" {
			exes = append(exes, filepath.Join(pf, "WorkBuddy", "WorkBuddy.exe"))
		}
		for _, exe := range exes {
			if isFile(exe) {
				return winLaunch(winProc{image: exe})
			}
		}
	}
	return fmt.Errorf("%s is not installed", id)
}

func openDesktopBuild(ctx context.Context, app desktopApp) error {
	if restartOnMac {
		for _, bundle := range macBundles(app) {
			info, ok := bundleInfo(bundle)
			if ok && info.hasID && info.id == app.id {
				return appOpen(ctx, bundle)
			}
		}
	}
	if restartOnWindows {
		if aumid := storeAUMID(app); aumid != "" && storeAppVersion(windowsStorePackages(), app.store, app.publisher) != "" {
			return winLaunch(winProc{aumid: aumid})
		}
		if dir, _ := app.registered(); dir != "" {
			return winLaunch(winProc{image: filepath.Join(dir, filepath.Base(app.win))})
		}
		if app.win != "" {
			for _, dir := range appFolders() {
				exe := filepath.Join(dir, app.win)
				if isFile(exe) {
					return winLaunch(winProc{image: exe})
				}
			}
		}
	}
	if dir := app.linuxDir(); dir != "" {
		for _, name := range []string{"codex", "chatgpt", app.id} {
			exe := filepath.Join(dir, name)
			if isFile(exe) {
				return proc.Command(exe).Start()
			}
		}
	}
	if app.onLinux != nil && app.onLinux.installed() {
		for _, dir := range proc.SystemDirs(app.onLinux.dirs...) {
			exe := filepath.Join(dir, app.onLinux.exe)
			if isFile(exe) {
				return proc.Command(exe).Start()
			}
		}
		for _, prog := range appEntryPrograms(app.onLinux.name, app.onLinux.scheme) {
			if programThere(prog) {
				return proc.Command(prog).Start()
			}
		}
	}
	return fmt.Errorf("could not find a program to open")
}
