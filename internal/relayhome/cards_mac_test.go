package relayhome

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// ZCode on a Mac is the app in /Applications or in the user's own
// Applications, not only the Windows installer path.
func TestZCodePlacesIncludeTheMacApp(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	places := zcodePlaces()
	wantWin := filepath.Join(local, "Programs", "ZCode", "ZCode.exe")
	wantSys := "/Applications/ZCode.app/Contents/MacOS/ZCode"
	wantHome := filepath.Join(home, "Applications", "ZCode.app", "Contents", "MacOS", "ZCode")
	got := map[string]bool{}
	for _, p := range places {
		got[p] = true
	}
	for _, p := range []string{wantWin, wantSys, wantHome} {
		if !got[p] {
			t.Errorf("missing %s in %q", p, places)
		}
	}
	if zcodeProgram() {
		t.Fatal("an empty home counted as ZCode")
	}
	if err := os.MkdirAll(filepath.Dir(wantHome), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(wantHome, []byte("not a binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !zcodeProgram() {
		t.Fatal("ZCode.app in ~/Applications was not found")
	}
}

// The WorkBuddy card asks Detected. HasApp cannot see it: the bundle is
// not in desktopApps. Off a Mac and Windows the data folder is the install.
func TestWorkBuddyCardUsesTheDetector(t *testing.T) {
	if runtime.GOOS == "darwin" || runtime.GOOS == "windows" {
		t.Skip("on a Mac and Windows the data folder is not the install; the program tests are TestWorkBuddyOnMacIsItsApp and TestWorkbuddyDetect*")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("WORKBUDDY_CONFIG_DIR", "")
	s := Spec{ID: "workbuddy", Name: "WorkBuddy", Kind: "app", Config: "fields"}
	if cardFor(s).Installed {
		t.Fatal("an empty home counted as WorkBuddy")
	}
	dir := filepath.Join(home, ".workbuddy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "models.json"), []byte("[]"), 0o644); err != nil {
		t.Fatal(err)
	}
	c := cardFor(s)
	if !c.Installed {
		t.Fatal("WorkBuddy's install was not counted")
	}
	if strings.Contains(strings.ToLower(c.Name), "magpie") {
		t.Fatal(c.Name)
	}
}
