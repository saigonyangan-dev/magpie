package agent

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/yetone/magpie/internal/appdir"
	"github.com/yetone/magpie/internal/proc"
)

// ErrAppNotInstalled is OpenInstalledApp's error when the desktop app
// isn't here at all, as against one that is but didn't open (a Store
// launch that failed, a timeout).
var ErrAppNotInstalled = errors.New("not installed")

// notInstalled is an ErrAppNotInstalled that says msg.
type notInstalled string

func (e notInstalled) Error() string        { return string(e) }
func (e notInstalled) Is(target error) bool { return target == ErrAppNotInstalled }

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
	if id == "cherrystudio" && restartOnWindows {
		if exe := cherryWinProgram(); exe != "" {
			return winLaunch(winProc{image: exe})
		}
	}
	app, ok := desktopApps[id]
	if !ok {
		return notInstalled(id + " has no desktop app this launcher opens")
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
	// Claude Desktop from Squirrel's setup, not the Store: its card counts
	// it installed by %LOCALAPPDATA%\AnthropicClaude\claude.exe
	// (desktopdir.Installed), which Store's open never reaches
	if id == "claude-desktop" && restartOnWindows {
		if exe := claudeSquirrelExe(); exe != "" {
			return winLaunch(winProc{image: exe})
		}
	}
	if last != nil {
		return last
	}
	return notInstalled(id + " is not installed")
}

// openWorkBuddy opens one of WorkBuddy's builds, the program
// workbuddyProgram finds: the same lookup its card's detect uses, so a
// card that says installed opens.
func openWorkBuddy(ctx context.Context, id string) error {
	if p := workbuddyProgram(id); p != "" {
		if strings.HasSuffix(strings.ToLower(p), ".app") {
			return appOpen(ctx, p)
		}
		return winLaunch(winProc{image: p})
	}
	return notInstalled(id + " is not installed")
}

// cherryWinProgram is Cherry Studio's exe on Windows, "" when there is
// none: "Cherry Studio\Cherry Studio.exe" under the app folders
// (electron-builder's per-user %LOCALAPPDATA%\Programs) and Program Files,
// then in the folders Windows' list of installed programs gives for
// "Cherry Studio" (a folder the user picked). An entry named otherwise
// ("Cherry Picker") is another program.
func cherryWinProgram() string {
	const name = "Cherry Studio.exe"
	var dirs []string
	for _, dir := range appFolders() {
		dirs = append(dirs, filepath.Join(dir, "Cherry Studio"))
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if pf := os.Getenv(env); pf != "" {
			dirs = append(dirs, filepath.Join(pf, "Cherry Studio"))
		}
	}
	dirs = append(dirs, uninstallLookup(func(display string) bool { return uninstallNameIs(display, "cherrystudio") })...)
	for _, dir := range dirsWith(dirs, name) {
		return filepath.Join(dir, name)
	}
	return ""
}

// claudeSquirrelExe is Claude Desktop's Squirrel launcher,
// %LOCALAPPDATA%\AnthropicClaude\claude.exe, "" when it isn't there.
func claudeSquirrelExe() string {
	local := appdir.Getenv("LOCALAPPDATA")
	if local == "" || !filepath.IsAbs(local) {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		local = filepath.Join(home, "AppData", "Local")
	}
	if exe := filepath.Join(local, "AnthropicClaude", "claude.exe"); isFile(exe) {
		return exe
	}
	return ""
}

// workbuddyAppOf is the macOS bundle of WorkBuddy's build id.
func workbuddyAppOf(id string) desktopApp {
	if id == "workbuddy-ai" {
		return workbuddyAIApp
	}
	return workbuddyApp
}

// workbuddyProgram is WorkBuddy build id's program here, "" when it isn't
// installed: on a Mac its bundle (by its own bundle id, so WorkBuddy AI's
// is never WorkBuddy's), on Windows its exe (workbuddyWinProgram).
func workbuddyProgram(id string) string {
	if restartOnMac {
		return workbuddyMacBundle(workbuddyAppOf(id))
	}
	if restartOnWindows {
		return workbuddyWinProgram(id)
	}
	return ""
}

// workbuddyMacBundle is app's bundle in the app folders or where Spotlight
// has it, by macBundle's rule; "" when there is none.
func workbuddyMacBundle(app desktopApp) string {
	for _, bundle := range macBundles(app) {
		if info, ok := bundleInfo(bundle); ok && (!info.hasID || info.id == app.id) {
			return bundle
		}
	}
	return ""
}

// workbuddyWinProgram is WorkBuddy build id's exe on Windows: in its
// installer's default folder, else in a folder Windows' list of installed
// programs gives for that build (D:\WorkBuddy\WorkBuddyAI, Chatwoot #680).
func workbuddyWinProgram(id string) string {
	return workbuddyWinExe(id, workbuddyWinDirs(id), workbuddyInstallDirs(id))
}

// workbuddyInstallDirs are the folders Windows' list of installed programs
// gives for WorkBuddy's build id, by its DisplayName ("WorkBuddy 5.6.0",
// "WorkBuddy AI 1.0"): its installer takes any folder the user picks, not
// only %LOCALAPPDATA%\Programs\WorkBuddy. The name says which build an
// entry is, so WorkBuddy AI's is never WorkBuddy's.
func workbuddyInstallDirs(id string) []string {
	name := "workbuddy"
	if id == "workbuddy-ai" {
		name = "workbuddyai"
	}
	return uninstallLookup(func(display string) bool { return uninstallNameIs(display, name) })
}

// workbuddyWinDirs are the folders build id's installer puts it in by
// default: %LOCALAPPDATA%\Programs and Program Files' WorkBuddy for
// WorkBuddy, their WorkBuddy AI for WorkBuddy AI. Each folder is the one
// build's, never the other's.
func workbuddyWinDirs(id string) []string {
	name := "WorkBuddy"
	if id == "workbuddy-ai" {
		name = "WorkBuddy AI"
	}
	var dirs []string
	for _, dir := range appFolders() {
		dirs = append(dirs, filepath.Join(dir, name))
	}
	for _, env := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		if pf := os.Getenv(env); pf != "" {
			dirs = append(dirs, filepath.Join(pf, name))
		}
	}
	return dirs
}

// workbuddyWinExe is build id's WorkBuddy program in one of the build's
// own folders, dirs[0] (its default folders) then dirs[1:] (folders the
// registry says hold that build), "" when none is. An exe named for the
// build comes first (WorkBuddy AI's has "WorkBuddyAI" in its name,
// WorkBuddy's has not); a folder with exactly one WorkBuddy program opens
// it for the build the folder is, since an exe there can't be told apart
// by its name. Uninstallers, updaters and helpers are never the program.
func workbuddyWinExe(id string, dirs ...[]string) string {
	wantAI := id == "workbuddy-ai"
	norm := strings.NewReplacer(" ", "", "-", "", "_", "")
	for _, list := range dirs {
		for _, dir := range list {
			var others []string
			ents, _ := os.ReadDir(dir)
			for _, e := range ents {
				if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".exe") {
					continue
				}
				exe := filepath.Join(dir, e.Name())
				if notTheProgram(exe) || !isFile(exe) {
					continue
				}
				base := norm.Replace(strings.ToLower(e.Name()))
				if !strings.HasPrefix(base, "workbuddy") {
					continue
				}
				if strings.HasPrefix(base, "workbuddyai") == wantAI {
					return exe
				}
				others = append(others, exe)
			}
			if len(others) == 1 {
				return others[0]
			}
		}
	}
	return ""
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
		if exe := app.squirrelExe(); exe != "" {
			return winLaunch(winProc{image: exe})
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
