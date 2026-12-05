package agent

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/yetone/magpie/internal/proc"
)

// OpenInstalledApp opens the desktop app for id. Codex uses OpenCodexApp
// where that app is installed. Other apps are started from the folder
// their installer registered, the same places HasApp looks. It does not
// change any config.
func OpenInstalledApp(ctx context.Context, id string) error {
	if id == "codex" && CodexAppInstalled() {
		return OpenCodexApp(ctx)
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
