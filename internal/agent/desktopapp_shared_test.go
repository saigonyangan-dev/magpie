package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// sharedAppSandbox points the desktop-app lookups at folders of the test's:
// app folders (macOS's /Applications, Windows' %LOCALAPPDATA%\Programs),
// no Spotlight, no Store packages, no uninstall entries, no Linux desktop
// entries, LOCALAPPDATA in the test's home.
func sharedAppSandbox(t *testing.T, goos string) (apps, local string) {
	t.Helper()
	root := t.TempDir()
	apps = filepath.Join(root, "Applications")
	local = filepath.Join(root, "Local")
	os.MkdirAll(apps, 0o755)
	os.MkdirAll(local, 0o755)
	wasF, wasS, wasOS, wasP, wasU := appFolders, spotlightApps, linuxAppOS, windowsStorePackages, uninstallLookup
	t.Cleanup(func() {
		appFolders, spotlightApps, linuxAppOS, windowsStorePackages, uninstallLookup = wasF, wasS, wasOS, wasP, wasU
	})
	appFolders = func() []string { return []string{apps} }
	spotlightApps = func(string) []string { return nil }
	linuxAppOS = goos
	windowsStorePackages = func() []string { return nil }
	uninstallLookup = func(func(string) bool) []string { return nil }
	t.Setenv("LOCALAPPDATA", local)
	return apps, local
}

func writeBundle(t *testing.T, apps, name, id, version string) {
	t.Helper()
	p := filepath.Join(apps, name, "Contents", "Info.plist")
	os.MkdirAll(filepath.Dir(p), 0o755)
	plist := "<plist><dict><key>CFBundleIdentifier</key><string>" + id + "</string>" +
		"<key>CFBundleShortVersionString</key><string>" + version + "</string></dict></plist>"
	if err := os.WriteFile(p, []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeExe(t *testing.T, p string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte("MZ"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// A customer with only Kimi Code Desktop, Hermes Desktop or the Factory
// App (Droid's) installed saw the card 未安装: the launcher looked for the
// kimi, hermes or droid command alone, as it did for OpenCode. Each app is
// found by its own bundle (its bundle id, not a folder of the same name),
// and a config folder alone is no sign of it.
func TestSharedCardDesktopAppsOnMac(t *testing.T) {
	for _, tc := range []struct {
		agent, name, id, version string
	}{
		{"kimi", "Kimi Code.app", "com.kimi.code.desktop", "1.7.0"},
		{"kimi", "Kimi Code Canary.app", "com.kimi.code.desktop.canary", "1.7.1"},
		{"hermes", "Hermes Agent.app", "com.nousresearch.hermes-bundled", "1.0.2"},
		{"hermes", "Hermes.app", "com.nousresearch.hermes", "1.0.2"},
		{"droid", "Factory.app", "ai.factory.desktop", "1.31.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apps, _ := sharedAppSandbox(t, "darwin")
			a := &Agent{ID: tc.agent}
			if a.HasApp() {
				t.Fatal("found with nothing installed")
			}
			writeBundle(t, apps, tc.name, "com.example.other", "9.9")
			if a.HasApp() {
				t.Fatalf("%s with another app's bundle id taken for %s", tc.name, tc.agent)
			}
			writeBundle(t, apps, tc.name, tc.id, tc.version)
			if !a.HasApp() {
				t.Fatalf("%s (%s) not found", tc.name, tc.id)
			}
			if got := a.AppVersion(); got != tc.version {
				t.Fatalf("version %q, want %q", got, tc.version)
			}
		})
	}
}

// On Windows Kimi Code Desktop is an assisted per-user NSIS install,
// %LOCALAPPDATA%\Programs\Kimi Code\Kimi Code.exe by default; Hermes
// Desktop is MSIX only, the Store's package or the .appinstaller's; the
// Factory App is a per-user Squirrel install, %LOCALAPPDATA%\Factory with
// its factory-desktop.exe launcher and app-<version> folders.
func TestSharedCardDesktopAppsOnWindows(t *testing.T) {
	t.Run("Kimi Code", func(t *testing.T) {
		apps, _ := sharedAppSandbox(t, "windows")
		a := &Agent{ID: "kimi"}
		writeExe(t, filepath.Join(apps, "Kimi Code", "resources", "app.asar"))
		if a.HasApp() {
			t.Fatal("a folder without Kimi Code.exe taken for the app")
		}
		writeExe(t, filepath.Join(apps, "Kimi Code", "Kimi Code.exe"))
		if !a.HasApp() {
			t.Fatal("Kimi Code.exe not found")
		}
	})
	for _, tc := range []struct{ name, pkg, version string }{
		{"Hermes from the Store", "NousResearchInc.HermesAgent_1.0.2.0_arm64__sznbd6dv1j3v4", "1.0.2.0"},
		{"Hermes sideloaded", "NousResearch.HermesBundled_1.0.2.0_x64__e60prshbsznhj", "1.0.2.0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sharedAppSandbox(t, "windows")
			a := &Agent{ID: "hermes"}
			pkgs := []string{"NousResearch.HermesBundled_1.0.2.0_neutral_split.scale-125_e60prshbsznhj", "Other.Hermes_1.0.0.0_x64__abc"}
			windowsStorePackages = func() []string { return pkgs }
			if a.HasApp() {
				t.Fatal("a resource package or another publisher's taken for Hermes")
			}
			pkgs = append(pkgs, tc.pkg)
			if !a.HasApp() || a.AppVersion() != tc.version {
				t.Fatalf("HasApp %v, version %q, want %q", a.HasApp(), a.AppVersion(), tc.version)
			}
			if got, want := storeAUMID(hermesDesktop), "NousResearchInc.HermesAgent_sznbd6dv1j3v4!HermesBundled"; got != want {
				t.Fatalf("open target %q, want %q", got, want)
			}
		})
	}
	t.Run("Factory in LOCALAPPDATA", func(t *testing.T) {
		_, local := sharedAppSandbox(t, "windows")
		a := &Agent{ID: "droid"}
		os.MkdirAll(filepath.Join(local, "Factory", "packages"), 0o755)
		writeExe(t, filepath.Join(local, "Factory", "Update.exe"))
		if a.HasApp() {
			t.Fatal("Squirrel's folder and updater taken for the app")
		}
		writeExe(t, filepath.Join(local, "Factory", "factory-desktop.exe"))
		writeExe(t, filepath.Join(local, "Factory", "app-1.29.0", "factory-desktop.exe"))
		writeExe(t, filepath.Join(local, "Factory", "app-1.31.0", "factory-desktop.exe"))
		os.MkdirAll(filepath.Join(local, "Factory", "app-2.0.0"), 0o755) // half-written update
		if !a.HasApp() {
			t.Fatal("factory-desktop.exe not found")
		}
		if got := factoryDesktop.squirrelExe(); got != filepath.Join(local, "Factory", "factory-desktop.exe") {
			t.Fatalf("opens %q, want the launcher", got)
		}
		if got := a.AppVersion(); got != "1.31.0" {
			t.Fatalf("version %q, want 1.31.0", got)
		}
	})
	t.Run("Factory where its uninstall entry says", func(t *testing.T) {
		sharedAppSandbox(t, "windows")
		dir := filepath.Join(t.TempDir(), "elsewhere")
		writeExe(t, filepath.Join(dir, "factory-desktop.exe"))
		other := filepath.Join(t.TempDir(), "factorio")
		writeExe(t, filepath.Join(other, "factory-desktop.exe"))
		uninstallLookup = func(match func(string) bool) []string {
			var out []string
			if match("Factorio") {
				out = append(out, other)
			}
			if match("Factory") {
				out = append(out, dir)
			}
			return out
		}
		if got := factoryDesktop.squirrelExe(); got != filepath.Join(dir, "factory-desktop.exe") {
			t.Fatalf("found %q, want the one the Factory entry names", got)
		}
	})
}

// On Linux Kimi Code Desktop's deb installs /opt/Kimi Code and the Factory
// App's /usr/lib/factory-desktop, each an Electron app with its
// resources/app.asar beside the program.
func TestSharedCardDesktopAppsOnLinux(t *testing.T) {
	for _, tc := range []struct{ agent, dir, exe string }{
		{"kimi", "/opt/Kimi Code", "kimi-code"},
		{"droid", "/usr/lib/factory-desktop", "factory-desktop"},
	} {
		t.Run(tc.agent, func(t *testing.T) {
			sharedAppSandbox(t, "linux")
			root := t.TempDir()
			t.Setenv("MAGPIE_TEST_SANDBOX", root)
			t.Setenv("XDG_DATA_HOME", filepath.Join(root, "share"))
			t.Setenv("XDG_DATA_DIRS", filepath.Join(root, "none"))
			a := &Agent{ID: tc.agent}
			dir := filepath.Join(root, "system", filepath.FromSlash(tc.dir))
			writeExe(t, filepath.Join(dir, tc.exe))
			if a.HasApp() {
				t.Fatal("found without its resources/app.asar")
			}
			writeExe(t, filepath.Join(dir, "resources", "app.asar"))
			if !a.HasApp() {
				t.Fatalf("%s not found", filepath.Join(tc.dir, tc.exe))
			}
		})
	}
}

// 打开 on these cards opens the app the card found, by the same lookup:
// the bundle on a Mac, the Squirrel launcher (never Update.exe) or the
// Store package's AUMID on Windows.
func TestSharedCardDesktopAppsOpen(t *testing.T) {
	wasMac, wasWin, wasOpen, wasLaunch := restartOnMac, restartOnWindows, appOpen, winLaunch
	t.Cleanup(func() { restartOnMac, restartOnWindows, appOpen, winLaunch = wasMac, wasWin, wasOpen, wasLaunch })
	var did []string
	appOpen = func(_ context.Context, b string) error { did = append(did, "open "+b); return nil }
	winLaunch = func(p winProc) error { did = append(did, "launch "+p.image+p.aumid); return nil }

	t.Run("Kimi Code on a Mac", func(t *testing.T) {
		did = nil
		restartOnMac, restartOnWindows = true, false
		apps, _ := sharedAppSandbox(t, "darwin")
		writeBundle(t, apps, "Kimi Code.app", "com.kimi.code.desktop", "1.7.0")
		if err := OpenInstalledApp(context.Background(), "kimi"); err != nil {
			t.Fatal(err)
		}
		if want := "open " + filepath.Join(apps, "Kimi Code.app"); len(did) != 1 || did[0] != want {
			t.Fatalf("did %q, want %q", did, want)
		}
	})
	t.Run("Factory on Windows", func(t *testing.T) {
		did = nil
		restartOnMac, restartOnWindows = false, true
		_, local := sharedAppSandbox(t, "windows")
		writeExe(t, filepath.Join(local, "Factory", "Update.exe"))
		writeExe(t, filepath.Join(local, "Factory", "factory-desktop.exe"))
		if err := OpenInstalledApp(context.Background(), "droid"); err != nil {
			t.Fatal(err)
		}
		if want := "launch " + filepath.Join(local, "Factory", "factory-desktop.exe"); len(did) != 1 || did[0] != want {
			t.Fatalf("did %q, want %q", did, want)
		}
	})
	t.Run("Hermes from the Store", func(t *testing.T) {
		did = nil
		restartOnMac, restartOnWindows = false, true
		sharedAppSandbox(t, "windows")
		windowsStorePackages = func() []string { return []string{"NousResearchInc.HermesAgent_1.0.2.0_x64__sznbd6dv1j3v4"} }
		if err := OpenInstalledApp(context.Background(), "hermes"); err != nil {
			t.Fatal(err)
		}
		if want := "launch NousResearchInc.HermesAgent_sznbd6dv1j3v4!HermesBundled"; len(did) != 1 || did[0] != want {
			t.Fatalf("did %q, want %q", did, want)
		}
	})
	t.Run("nothing installed", func(t *testing.T) {
		did = nil
		restartOnMac, restartOnWindows = false, true
		sharedAppSandbox(t, "windows")
		if err := OpenInstalledApp(context.Background(), "droid"); err == nil || len(did) != 0 {
			t.Fatalf("err %v, did %q", err, did)
		}
	})
}
