package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// The main screen's ZCode card counts it installed by ZCode.exe under
// %LOCALAPPDATA%\Programs\ZCode, and its 打开 button opens that program,
// not "zcode has no desktop app this launcher opens".
func TestOpenInstalledAppOpensZCode(t *testing.T) {
	dir := t.TempDir()
	openappExe(t, filepath.Join(dir, "ZCode", "ZCode.exe"))
	wasWin, wasMac, wasFolders, wasLaunch := restartOnWindows, restartOnMac, appFolders, winLaunch
	restartOnWindows, restartOnMac = true, false
	appFolders = func() []string { return []string{dir} }
	var opened string
	winLaunch = func(p winProc) error { opened = p.image; return nil }
	t.Cleanup(func() {
		restartOnWindows, restartOnMac, appFolders, winLaunch = wasWin, wasMac, wasFolders, wasLaunch
	})
	if err := OpenInstalledApp(context.Background(), "zcode"); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "ZCode", "ZCode.exe"); opened != want {
		t.Fatalf("opened %q, want %q", opened, want)
	}
}

// WorkBuddy 5.6's installer puts WorkBuddy.exe under
// %LOCALAPPDATA%\Programs\WorkBuddy, or C:\Program Files\WorkBuddy.
func TestOpenInstalledAppOpensWorkBuddy(t *testing.T) {
	dir := t.TempDir()
	openappExe(t, filepath.Join(dir, "WorkBuddy", "WorkBuddy.exe"))
	wasWin, wasFolders, wasLaunch := restartOnWindows, appFolders, winLaunch
	restartOnWindows = true
	appFolders = func() []string { return []string{dir} }
	var opened string
	winLaunch = func(p winProc) error { opened = p.image; return nil }
	t.Cleanup(func() { restartOnWindows, appFolders, winLaunch = wasWin, wasFolders, wasLaunch })
	if err := OpenInstalledApp(context.Background(), "workbuddy"); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "WorkBuddy", "WorkBuddy.exe"); opened != want {
		t.Fatalf("opened %q, want %q", opened, want)
	}
}

func TestOpenInstalledAppFindsWorkBuddyInProgramFiles(t *testing.T) {
	pf := t.TempDir()
	openappExe(t, filepath.Join(pf, "WorkBuddy", "WorkBuddy.exe"))
	t.Setenv("ProgramFiles", pf)
	wasWin, wasFolders, wasLaunch := restartOnWindows, appFolders, winLaunch
	restartOnWindows = true
	appFolders = func() []string { return nil }
	var opened string
	winLaunch = func(p winProc) error { opened = p.image; return nil }
	t.Cleanup(func() { restartOnWindows, appFolders, winLaunch = wasWin, wasFolders, wasLaunch })
	if err := OpenInstalledApp(context.Background(), "workbuddy"); err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(pf, "WorkBuddy", "WorkBuddy.exe"); opened != want {
		t.Fatalf("opened %q, want %q", opened, want)
	}
}

func openappExe(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("MZ"), 0o755); err != nil {
		t.Fatal(err)
	}
}
