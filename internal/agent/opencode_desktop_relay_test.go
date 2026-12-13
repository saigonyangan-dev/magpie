package agent

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"testing"
)

// fakeOpenCodeCLI puts a CLI named opencode on the test's PATH, which
// says version v.
func fakeOpenCodeCLI(t *testing.T, v string) string {
	t.Helper()
	wasRun := runVersion
	runVersion = func(string) string { return "opencode v" + v }
	versions = memo{}
	t.Cleanup(func() { runVersion = wasRun; versions = memo{} })
	bin := filepath.Join(os.Getenv("PATH"), "opencode")
	writeTestFile(t, bin, "#!/bin/sh\necho opencode v"+v+"\n", 0o755)
	return bin
}

// Relay Launcher's OpenCode card tells the CLI from the desktop app: on a
// Mac with only OpenCode.app, only the CLI, and both, it says which is
// here, each with its own version, and either is OpenCode installed.
func TestOpenCodeInstalledVariantsMac(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script as the CLI")
	}
	home, apps := openCodeDesktopMac(t)
	a := opencode(home, filepath.Join(home, ".config"))
	if o := OpenCodeInstalled(a); o.Variant() != "" || o.CLI || o.App {
		t.Fatalf("nothing here: %+v", o)
	}

	// only the desktop app
	installApp(t, apps, "OpenCode.app", openCodeAppPlist)
	o := OpenCodeInstalled(a)
	if o.Variant() != "app" || !o.App || o.CLI || o.AppVersion != "2.4.4" || o.CLIVersion != "" {
		t.Fatalf("only OpenCode.app: %+v", o)
	}
	if !a.Detected() || a.CLIMissing() {
		t.Fatalf("only OpenCode.app: detected %v, missing %v", a.Detected(), a.CLIMissing())
	}

	// both: the CLI and the app, each with its version
	bin := fakeOpenCodeCLI(t, "1.14.3")
	o = OpenCodeInstalled(a)
	if o.Variant() != "both" || o.CLIVersion != "1.14.3" || o.AppVersion != "2.4.4" {
		t.Fatalf("CLI and OpenCode.app: %+v (bin %s)", o, bin)
	}

	// only the CLI
	os.RemoveAll(filepath.Join(apps, "OpenCode.app"))
	o = OpenCodeInstalled(a)
	if o.Variant() != "cli" || o.App || o.AppVersion != "" || o.CLIVersion != "1.14.3" {
		t.Fatalf("only the CLI: %+v", o)
	}

	os.Remove(bin)

	// a WSL distro's OpenCode is never the Mac's app or CLI
	if o := OpenCodeInstalled(&Agent{ID: "opencode@wsl:Ubuntu", WSL: "Ubuntu", Bin: "opencode"}); o.Variant() != "" {
		t.Fatalf("WSL twin: %+v", o)
	}
}

// On Windows the card counts OpenCode Desktop's one-click install, and
// the folder its installer registered, as the desktop app.
func TestOpenCodeInstalledWindowsDesktop(t *testing.T) {
	home, apps := openCodeDesktopMac(t)
	judgeFor(t, "windows")
	linuxAppOS = "windows"
	a := opencode(home, filepath.Join(home, ".config"))
	a.Bin = "magpie-test-gone-opencode"
	if o := OpenCodeInstalled(a); o.Variant() != "" {
		t.Fatalf("nothing here: %+v", o)
	}
	writeTestFile(t, filepath.Join(apps, "ai.opencode.desktop", "OpenCode.exe"), "MZ", 0o755)
	writeTestFile(t, filepath.Join(apps, "ai.opencode.desktop", "resources", "opencode-cli.version"), "2.4.4", 0o644)
	if o := OpenCodeInstalled(a); o.Variant() != "app" || o.AppVersion != "2.4.4" {
		t.Fatalf("Programs\\ai.opencode.desktop: %+v", o)
	}
	os.RemoveAll(filepath.Join(apps, "ai.opencode.desktop"))
	elsewhere := t.TempDir()
	writeTestFile(t, filepath.Join(elsewhere, "OpenCode.exe"), "MZ", 0o755)
	windowsRegisteredApp = func(guid string) (string, string) {
		if guid == "d074f30d-5f88-5885-b075-be1348cc7676" {
			return elsewhere, "2.4.6"
		}
		return "", ""
	}
	if o := OpenCodeInstalled(a); o.Variant() != "app" || o.AppVersion != "2.4.6" {
		t.Fatalf("registered elsewhere: %+v", o)
	}
}

func forcePids(ps []forceProc) (pids, app, cli []int) {
	for _, p := range ps {
		pids = append(pids, p.pid)
		if p.app {
			app = append(app, p.pid)
		}
		if p.cli {
			cli = append(cli, p.pid)
		}
	}
	sort.Ints(pids)
	sort.Ints(app)
	sort.Ints(cli)
	return
}

func sameInts(a []int, b ...int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// unixProcsFake has pidsMatching answer from procs, by pid, as pgrep -f
// would: each command line the pattern matches.
func unixProcsFake(t *testing.T, procs map[int]string) {
	t.Helper()
	was := pidsMatching
	pidsMatching = func(pat string) map[int]unixProc {
		re := regexp.MustCompile(pat)
		out := map[int]unixProc{}
		for pid, cmd := range procs {
			if re.MatchString(cmd) {
				out[pid] = unixProc{cmd: cmd}
			}
		}
		return out
	}
	t.Cleanup(func() { pidsMatching = was })
}

func restartOS(t *testing.T, win, mac, linux bool) {
	t.Helper()
	wasWin, wasMac, wasLinux := restartOnWindows, restartOnMac, restartOnLinux
	restartOnWindows, restartOnMac, restartOnLinux = win, mac, linux
	t.Cleanup(func() { restartOnWindows, restartOnMac, restartOnLinux = wasWin, wasMac, wasLinux })
}

// After Connect on a Mac: OpenCode.app (opened again), its opencode-cli
// background service and a CLI's service (ended, no terminal, no app
// opened for them) and the TUI (a new terminal) are all ended; nothing
// that only names OpenCode's files is.
func TestOpenCodeForceRestartMac(t *testing.T) {
	_, apps := openCodeDesktopMac(t)
	restartOS(t, false, true, false)
	installApp(t, apps, "OpenCode.app", openCodeAppPlist)
	installApp(t, apps, "OpenCode Dev.app", regexp.MustCompile(`ai\.opencode\.desktop`).ReplaceAllString(openCodeAppPlist, "ai.opencode.desktop.dev"))
	app := filepath.Join(apps, "OpenCode.app")
	dev := filepath.Join(apps, "OpenCode Dev.app")
	unixProcsFake(t, map[int]string{
		70: app + "/Contents/MacOS/OpenCode",
		71: app + "/Contents/Frameworks/OpenCode Helper (Renderer).app/Contents/MacOS/OpenCode Helper (Renderer) --type=renderer",
		72: app + "/Contents/MacOS/opencode-cli serve --service",
		73: dev + "/Contents/MacOS/OpenCode",
		80: "/Users/u/.opencode/bin/opencode",
		81: "/opt/homebrew/bin/opencode serve --service",
		82: "/usr/bin/vim /Users/u/.config/opencode/opencode.json",
		83: "node /usr/local/lib/node_modules/@opencode/cli/bin/opencode",
	})
	pids, appPids, cli := forcePids(findForce(forceSpecs["opencode"]))
	if !sameInts(pids, 70, 71, 72, 73, 80, 81, 83) || !sameInts(appPids, 70, 71, 73) || !sameInts(cli, 80, 83) {
		t.Fatalf("ended %v, app %v, terminal %v", pids, appPids, cli)
	}

	// only the background service left running: ended, nothing opened
	unixProcsFake(t, map[int]string{72: app + "/Contents/MacOS/opencode-cli serve --service"})
	pids, appPids, cli = forcePids(findForce(forceSpecs["opencode"]))
	if !sameInts(pids, 72) || len(appPids) != 0 || len(cli) != 0 {
		t.Fatalf("service only: ended %v, app %v, terminal %v", pids, appPids, cli)
	}
}

// On Linux OpenCode Desktop's deb runs from /opt/OpenCode, its service
// from its resources.
func TestOpenCodeForceRestartLinux(t *testing.T) {
	restartOS(t, false, false, true)
	unixProcsFake(t, map[int]string{
		90: "/opt/OpenCode/ai.opencode",
		91: "/opt/OpenCode/ai.opencode --type=zygote",
		92: "/opt/OpenCode/resources/opencode-cli serve --service",
		93: "opencode",
		94: "/tmp/.mount_OpenCoXyz/resources/opencode-cli serve --service",
		95: "/usr/bin/opencode-rune",
		96: "/usr/share/opencode-rune/opencode-cli serve --service",
	})
	pids, appPids, cli := forcePids(findForce(forceSpecs["opencode"]))
	if !sameInts(pids, 90, 91, 92, 93, 94, 95, 96) || !sameInts(appPids, 90, 91, 95) || !sameInts(cli, 93) {
		t.Fatalf("ended %v, app %v, terminal %v", pids, appPids, cli)
	}
}

// On Windows: OpenCode Desktop's OpenCode.exe in its Programs folder (the
// main process is the one opened again), its opencode-cli.exe service,
// the CLI's TUI and its service; another program's OpenCode.exe is left.
func TestOpenCodeForceRestartWindows(t *testing.T) {
	restartOS(t, true, false, false)
	wasProcs, wasReg := winProcs, windowsRegisteredApp
	t.Cleanup(func() { winProcs, windowsRegisteredApp = wasProcs, wasReg })
	beta := t.TempDir()
	writeTestFile(t, filepath.Join(beta, "OpenCode Beta.exe"), "MZ", 0o755)
	windowsRegisteredApp = func(guid string) (string, string) {
		if guid == "2e1ed2cc-b17a-5964-94e2-e2fb97abadd2" {
			return beta, "2.4.4"
		}
		return "", ""
	}
	prog := `C:\Users\u\AppData\Local\Programs\ai.opencode.desktop\`
	all := map[string][]winProc{
		"OpenCode.exe": {
			{pid: 40, parent: 1, image: prog + `OpenCode.exe`},
			{pid: 41, parent: 40, image: prog + `OpenCode.exe`},
			{pid: 42, parent: 1, image: `C:\Other\OpenCode.exe`},
		},
		"OpenCode Beta.exe": {
			{pid: 45, parent: 1, image: filepath.Join(beta, "OpenCode Beta.exe")},
		},
		"opencode-desktop.exe": {
			{pid: 46, parent: 1, image: `C:\Users\u\AppData\Local\Programs\OpenCode Rune\opencode-desktop.exe`},
		},
		"opencode-cli.exe": {
			{pid: 50, parent: 40, image: prog + `resources\opencode-cli.exe`, cmd: `"` + prog + `resources\opencode-cli.exe" serve --service`},
		},
		"opencode.exe": {
			{pid: 60, image: `C:\Users\u\.opencode\bin\opencode.exe`, cmd: `opencode`},
			{pid: 61, image: `C:\Users\u\.opencode\bin\opencode.exe`, cmd: `"C:\Users\u\.opencode\bin\opencode.exe" serve --service`},
		},
	}
	winProcs = func(name string) []winProc { return all[name] }
	ps := findForce(forceSpecs["opencode"])
	pids, appPids, cli := forcePids(ps)
	if !sameInts(pids, 40, 41, 45, 46, 50, 60, 61) || !sameInts(appPids, 40, 41, 45, 46) || !sameInts(cli, 60) {
		t.Fatalf("ended %v, app %v, terminal %v", pids, appPids, cli)
	}
	for _, p := range ps {
		if p.pid == 41 && p.main.image != "" {
			t.Fatal("a child of OpenCode.exe taken for its main process")
		}
		if p.pid == 40 && p.main.image == "" {
			t.Fatal("OpenCode.exe's main process not kept to open again")
		}
	}
}

func TestOpenCodeSidecar(t *testing.T) {
	spec := forceSpecs["opencode"]
	for cmd, want := range map[string]bool{
		"/Applications/OpenCode.app/Contents/MacOS/opencode-cli serve --service": true,
		"opencode serve --service":                              true,
		`"C:\Program Files\x\opencode-cli.exe" serve --service`: true,
		"opencode":                           false,
		"/Users/u/.opencode/bin/opencode -c": false,
		"/Applications/OpenCode.app/Contents/MacOS/OpenCode":                      false,
		"/usr/bin/opencode-rune":                                                  false,
		"/Applications/OpenCode (Rune).app/Contents/MacOS/opencode-desktop serve": false,
	} {
		if got := sidecarOf(spec, cmd); got != want {
			t.Errorf("sidecarOf(%q) = %v, want %v", cmd, got, want)
		}
	}
	if sidecarOf(forceSpecs["codex"], "codex app-server") {
		t.Error("codex has no sidecar")
	}
}
