package agent

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// regEntry is one Uninstall entry of a stand-in registry.
type regEntry struct{ display, dir string }

// fakeUninstall makes uninstallLookup read entries, not this machine.
func fakeUninstall(t *testing.T, entries ...regEntry) {
	t.Helper()
	was := uninstallLookup
	uninstallLookup = func(match func(string) bool) []string {
		var dirs []string
		for _, e := range entries {
			if match(e.display) {
				dirs = append(dirs, e.dir)
			}
		}
		return cleanDirs(dirs)
	}
	t.Cleanup(func() { uninstallLookup = was })
}

// winBox is a Windows box with programs as its %LOCALAPPDATA%\Programs,
// nothing opened for real.
func winBox(t *testing.T) (home, programs string, opened *string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "AppData", "Local"))
	t.Setenv("ProgramFiles", "")
	t.Setenv("ProgramFiles(x86)", "")
	t.Setenv("WORKBUDDY_CONFIG_DIR", "")
	programs = filepath.Join(home, "AppData", "Local", "Programs")
	os.MkdirAll(programs, 0o755)
	wasWin, wasMac, wasFolders, wasLaunch, wasOpen := restartOnWindows, restartOnMac, appFolders, winLaunch, appOpen
	wasWBMac, wasWBWin, wasStore, wasOnly := workbuddyOnMac, workbuddyOnWindows, windowsStorePackages, workbuddyProgramOnly
	t.Cleanup(func() {
		restartOnWindows, restartOnMac, appFolders, winLaunch, appOpen = wasWin, wasMac, wasFolders, wasLaunch, wasOpen
		workbuddyOnMac, workbuddyOnWindows, windowsStorePackages, workbuddyProgramOnly = wasWBMac, wasWBWin, wasStore, wasOnly
	})
	workbuddyProgramOnly = true
	restartOnWindows, restartOnMac = true, false
	workbuddyOnMac = func() bool { return false }
	workbuddyOnWindows = func() bool { return true }
	windowsStorePackages = func() []string { return nil }
	appFolders = func() []string { return []string{programs} }
	opened = new(string)
	winLaunch = func(p winProc) error { *opened = p.image; return nil }
	appOpen = func(_ context.Context, b string) error { *opened = b; return nil }
	return home, programs, opened
}

func touch(t *testing.T, p string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("MZ"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestUninstallNameIs(t *testing.T) {
	for _, c := range []struct {
		display, name string
		want          bool
	}{
		{"WorkBuddy", "workbuddy", true},
		{"WorkBuddy 5.6.0", "workbuddy", true},
		{"WorkBuddy 5.6.0 (only current user)", "workbuddy", true},
		{"WorkBuddy AI 1.0.2", "workbuddy", false},
		{"WorkBuddy AI 1.0.2", "workbuddyai", true},
		{"WorkBuddyAI", "workbuddyai", true},
		{"WorkBuddy Helper", "workbuddy", false},
		{"ZCode", "zcode", true},
		{"ZCode v1.2.3 x64", "zcode", true},
		{"ZCode Helper Tools", "zcode", false},
		{"ZCodeX", "zcode", false},
		{"Cherry Studio 1.5.3", "cherrystudio", true},
		{"Cherry Studio (x64)", "cherrystudio", true},
		{"Cherry Picker", "cherrystudio", false},
		{"Cherry Studio Pro Tools", "cherrystudio", false},
		{"", "zcode", false},
		{"1.0", "zcode", false},
	} {
		if got := uninstallNameIs(c.display, c.name); got != c.want {
			t.Errorf("uninstallNameIs(%q, %q) = %v, want %v", c.display, c.name, got, c.want)
		}
	}
}

func TestNotTheProgram(t *testing.T) {
	for exe, want := range map[string]bool{
		"Uninstall WorkBuddy.exe": true, "unins000.exe": true, "Update.exe": true,
		"WorkBuddy Helper.exe": true, "crashpad_handler.exe": true, "Squirrel.exe": true,
		"elevate.exe": true, "WorkBuddy.exe": false, "ZCode.exe": false, "Cherry Studio.exe": false,
	} {
		if got := notTheProgram(exe); got != want {
			t.Errorf("notTheProgram(%q) = %v, want %v", exe, got, want)
		}
	}
}

func TestCleanDirs(t *testing.T) {
	got := cleanDirs([]string{"/a/b/", `"/a/b"`, "/A/B", "rel/dir", "", "/c/./d"})
	if want := []string{"/a/b", "/c/d"}; !slices.Equal(got, want) {
		t.Fatalf("cleanDirs = %q, want %q", got, want)
	}
}

// WorkBuddy is installed when its program is, wherever its installer put
// it (D:\WorkBuddy\WorkBuddyAI, Chatwoot #680), and never by its data
// folder, its uninstaller or another product's registry entry. Its card's
// detect and its Open find the same exe; WorkBuddy AI's card is never
// WorkBuddy's exe, nor the other way.
func TestWorkbuddyDetectAndOpenAgree(t *testing.T) {
	for _, c := range []struct {
		name    string
		setup   func(t *testing.T, home, programs string) []regEntry
		plain   string // the exe WorkBuddy's card opens, relative to home; "" not installed
		aiBuild string // WorkBuddy AI's
	}{
		{name: "data folder only", setup: func(t *testing.T, home, _ string) []regEntry {
			touch(t, filepath.Join(home, ".workbuddy", "models.json"))
			touch(t, filepath.Join(home, ".workbuddy-ai", "models.json"))
			return nil
		}},
		{name: "uninstaller only", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "WorkBuddy", "Uninstall WorkBuddy.exe"))
			return nil
		}},
		{name: "default folder", plain: "AppData/Local/Programs/WorkBuddy/WorkBuddy.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "WorkBuddy", "WorkBuddy.exe"))
			touch(t, filepath.Join(programs, "WorkBuddy", "Uninstall WorkBuddy.exe"))
			return nil
		}},
		{name: "AI in its default folder", aiBuild: "AppData/Local/Programs/WorkBuddy AI/WorkBuddy AI.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "WorkBuddy AI", "WorkBuddy AI.exe"))
			return nil
		}},
		{name: "AI's default folder with its exe named WorkBuddy", aiBuild: "AppData/Local/Programs/WorkBuddy AI/WorkBuddy.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "WorkBuddy AI", "WorkBuddy.exe"))
			return nil
		}},
		{name: "both default folders", plain: "AppData/Local/Programs/WorkBuddy/WorkBuddy.exe", aiBuild: "AppData/Local/Programs/WorkBuddy AI/WorkBuddy AI.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "WorkBuddy", "WorkBuddy.exe"))
			touch(t, filepath.Join(programs, "WorkBuddy AI", "WorkBuddy AI.exe"))
			return nil
		}},
		{name: "custom folder registered as WorkBuddy", plain: "D/WorkBuddy/WorkBuddyAI/WorkBuddy.exe", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "WorkBuddy", "WorkBuddyAI")
			touch(t, filepath.Join(dir, "WorkBuddy.exe"))
			touch(t, filepath.Join(dir, "Uninstall WorkBuddy.exe"))
			return []regEntry{{"WorkBuddy 5.6.0", dir}}
		}},
		{name: "custom folder registered as WorkBuddy AI", aiBuild: "D/WorkBuddy/WorkBuddyAI/WorkBuddy.exe", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "WorkBuddy", "WorkBuddyAI")
			touch(t, filepath.Join(dir, "WorkBuddy.exe"))
			return []regEntry{{"WorkBuddy AI 1.0.0", dir}}
		}},
		{name: "unrelated registry entry", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "Tools")
			touch(t, filepath.Join(dir, "WorkBuddy.exe"))
			return []regEntry{{"WorkBuddy Helper Tools", dir}}
		}},
		{name: "registered folder without the program", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "WorkBuddy")
			touch(t, filepath.Join(dir, "Uninstall WorkBuddy.exe"))
			return []regEntry{{"WorkBuddy", dir}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, programs, opened := winBox(t)
			fakeUninstall(t, c.setup(t, home, programs)...)
			for id, want := range map[string]string{"workbuddy": c.plain, "workbuddy-ai": c.aiBuild} {
				app := workbuddyAppOf(id)
				dir := filepath.Join(home, ".workbuddy")
				if id == "workbuddy-ai" {
					dir += "-ai"
				}
				got := workbuddyHere(id, dir, filepath.Join(dir, "models.json"), app)
				if got != (want != "") {
					t.Errorf("%s installed = %v, want %v", id, got, want != "")
				}
				*opened = ""
				err := OpenInstalledApp(context.Background(), id)
				if want == "" {
					if err == nil {
						t.Errorf("%s opened %q with nothing installed", id, *opened)
					}
					continue
				}
				if err != nil || *opened != filepath.Join(home, filepath.FromSlash(want)) {
					t.Errorf("%s opened %q (%v), want %s", id, *opened, err, want)
				}
			}
		})
	}
}

// ZCode's card and its 打开 button use one lookup: the program in its
// default folders, a folder registered as ZCode, or a ZCode.app Spotlight
// has. ~/.zcode, an uninstaller or "ZCode Helper Tools" are not ZCode.
func TestZCodeProgramDetectAndOpenAgree(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, home, programs string) []regEntry
		want  string
	}{
		{name: "nothing", setup: func(*testing.T, string, string) []regEntry { return nil }},
		{name: "data folder only", setup: func(t *testing.T, home, _ string) []regEntry {
			touch(t, filepath.Join(home, ".zcode", "v2", "config.json"))
			return nil
		}},
		{name: "default folder", want: "AppData/Local/Programs/ZCode/ZCode.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "ZCode", "ZCode.exe"))
			return nil
		}},
		{name: "custom folder", want: "D/Apps/ZCode/ZCode.exe", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "Apps", "ZCode")
			touch(t, filepath.Join(dir, "ZCode.exe"))
			return []regEntry{{"ZCode 1.4.0", dir}}
		}},
		{name: "unrelated entry", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "Helper")
			touch(t, filepath.Join(dir, "ZCode.exe"))
			return []regEntry{{"ZCode Helper Tools", dir}}
		}},
		{name: "uninstaller only", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "D", "ZCode")
			touch(t, filepath.Join(dir, "Uninstall ZCode.exe"))
			return []regEntry{{"ZCode", dir}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, programs, opened := winBox(t)
			fakeUninstall(t, c.setup(t, home, programs)...)
			want := ""
			if c.want != "" {
				want = filepath.Join(home, filepath.FromSlash(c.want))
			}
			if got := ZCodeProgram(); got != want {
				t.Fatalf("ZCodeProgram = %q, want %q", got, want)
			}
			err := OpenInstalledApp(context.Background(), "zcode")
			if (err == nil) != (want != "") || *opened != want {
				t.Fatalf("open: %q (%v), want %q", *opened, err, want)
			}
		})
	}
}

// On a Mac, a ZCode.app outside the app folders is found by Spotlight, by
// its name, and opened.
func TestZCodeOnMacSpotlight(t *testing.T) {
	_, _, opened := winBox(t)
	restartOnWindows, restartOnMac = false, true
	appFolders = func() []string { return []string{t.TempDir()} }
	bundle := filepath.Join(t.TempDir(), "Volumes", "Ext", "ZCode.app")
	os.MkdirAll(bundle, 0o755)
	was := zcodeSpotlight
	zcodeSpotlight = func() []string { return []string{bundle} }
	t.Cleanup(func() { zcodeSpotlight = was })
	if got := ZCodeProgram(); got != bundle {
		t.Fatalf("ZCodeProgram = %q", got)
	}
	if err := OpenInstalledApp(context.Background(), "zcode"); err != nil || *opened != bundle {
		t.Fatalf("opened %q (%v)", *opened, err)
	}
	zcodeSpotlight = func() []string { return nil }
	if got := ZCodeProgram(); got != "" {
		t.Fatalf("nothing there, got %q", got)
	}
}

func TestCherryStudioOpensOnWindows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, home, programs string) []regEntry
		want  string
	}{
		{name: "default folder", want: "AppData/Local/Programs/Cherry Studio/Cherry Studio.exe", setup: func(t *testing.T, _, programs string) []regEntry {
			touch(t, filepath.Join(programs, "Cherry Studio", "Cherry Studio.exe"))
			return nil
		}},
		{name: "custom folder", want: "E/Cherry/Cherry Studio.exe", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "E", "Cherry")
			touch(t, filepath.Join(dir, "Cherry Studio.exe"))
			return []regEntry{{"Cherry Studio 1.5.3", dir}}
		}},
		{name: "Cherry Picker", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "E", "Picker")
			touch(t, filepath.Join(dir, "Cherry Studio.exe"))
			return []regEntry{{"Cherry Picker", dir}}
		}},
		{name: "uninstaller only", setup: func(t *testing.T, home, _ string) []regEntry {
			dir := filepath.Join(home, "E", "Cherry")
			touch(t, filepath.Join(dir, "Uninstall Cherry Studio.exe"))
			return []regEntry{{"Cherry Studio", dir}}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home, programs, opened := winBox(t)
			fakeUninstall(t, c.setup(t, home, programs)...)
			want := ""
			if c.want != "" {
				want = filepath.Join(home, filepath.FromSlash(c.want))
			}
			if got := cherryWinProgram(); got != want {
				t.Fatalf("cherryWinProgram = %q, want %q", got, want)
			}
			err := OpenInstalledApp(context.Background(), "cherrystudio")
			if (err == nil) != (want != "") || *opened != want {
				t.Fatalf("open: %q (%v), want %q", *opened, err, want)
			}
		})
	}
}

// Claude Desktop from Squirrel's setup is opened by its claude.exe when
// no Store package is there.
func TestClaudeDesktopSquirrelOpens(t *testing.T) {
	home, _, opened := winBox(t)
	fakeUninstall(t)
	if err := OpenInstalledApp(context.Background(), "claude-desktop"); err == nil {
		t.Fatalf("opened %q with nothing installed", *opened)
	}
	exe := touch(t, filepath.Join(home, "AppData", "Local", "AnthropicClaude", "claude.exe"))
	if err := OpenInstalledApp(context.Background(), "claude-desktop"); err != nil || *opened != exe {
		t.Fatalf("opened %q (%v), want %q", *opened, err, exe)
	}
}

// Antigravity installed to a folder the user picked is restarted: its exe
// in the registered folder is the app, one elsewhere isn't.
func TestAgRestartMatchesRegisteredFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Tools", "AG")
	exe := touch(t, filepath.Join(dir, "Antigravity.exe"))
	was := windowsRegisteredApp
	windowsRegisteredApp = func(string) (string, string) { return dir, "2.0.0" }
	t.Cleanup(func() { windowsRegisteredApp = was })
	match := restartApps["antigravity"].win
	for image, want := range map[string]bool{
		exe:                  true,
		strings.ToUpper(exe): true,
		`C:\Users\me\AppData\Local\Programs\antigravity\Antigravity.exe`: true,
		filepath.Join(t.TempDir(), "Other", "Antigravity.exe"):           false,
		filepath.Join(dir, "sub", "Antigravity.exe"):                     false,
		filepath.Join(dir, "Other.exe"):                                  false,
	} {
		if got := match(image); got != want {
			t.Errorf("%q: %v, want %v", image, got, want)
		}
	}
	if !winInDir(`D:\Tools\AG\Antigravity.exe`, `d:/tools/ag/`) || winInDir(`D:\Tools\AG\Antigravity.exe`, "") {
		t.Error("winInDir")
	}
}

func TestForceRestartPatternsMore(t *testing.T) {
	if !slices.Contains(forceSpecs["pi"].node, "@earendil-works/pi-coding-agent/") {
		t.Error("pi: @earendil-works/pi-coding-agent/")
	}
	if !slices.Contains(forceSpecs["opencode"].node, "@opencode/cli/") {
		t.Error("opencode: @opencode/cli/")
	}
	for _, name := range []string{"DeepSeek Harness.exe", "DSH NEXT.exe", "DSH Desktop.exe"} {
		image := `C:\Users\me\AppData\Local\Programs\x\` + name
		if !slices.ContainsFunc(forceSpecs["dsh"].winApp, func(r restartable) bool { return r.winExe == name && r.win(image) }) {
			t.Errorf("dsh: %s", name)
		}
	}
}

func TestGrokCliBinGrokHomeFirst(t *testing.T) {
	gh := t.TempDir()
	t.Setenv("GROK_HOME", gh)
	bin := touch(t, filepath.Join(gh, "bin", exe("grok")))
	if got, _ := (&Agent{ID: "grok", Bin: "grok"}).cliBin(); got != bin {
		t.Fatalf("grok cliBin = %q, want %q", got, bin)
	}
	if got := grokHomeBin("codex"); got != "" {
		t.Fatalf("another agent: %q", got)
	}
	t.Setenv("GROK_HOME", t.TempDir())
	if got := grokHomeBin("grok"); got != "" {
		t.Fatalf("empty GROK_HOME: %q", got)
	}
}

func TestSpotlightAsksAppsOutsideTheMap(t *testing.T) {
	ids := spotlightIDs()
	for _, id := range []string{"com.tencent.workbuddy.mac", "com.workbuddy.workbuddy-ai", "com.openai.codex", "com.openmausbot.app", "net.aiuo.pi-desktop"} {
		if !slices.Contains(ids, id) {
			t.Errorf("%s not asked", id)
		}
	}
	if !slices.IsSorted(ids) || len(slices.Compact(slices.Clone(ids))) != len(ids) {
		t.Error("ids not sorted once each")
	}
}

// magpie's own build (not Relay Launcher's) still counts WorkBuddy's data
// folder on Windows when no exe is found, as before.
func TestWorkbuddyDataFolderCountsOutsideRelay(t *testing.T) {
	home, _, _ := winBox(t)
	fakeUninstall(t)
	workbuddyProgramOnly = false
	dir := filepath.Join(home, ".workbuddy")
	touch(t, filepath.Join(dir, "models.json"))
	if !workbuddyHere("workbuddy", dir, filepath.Join(dir, "models.json"), workbuddyAppOf("workbuddy")) {
		t.Error("data folder not counted outside Relay Launcher")
	}
}
