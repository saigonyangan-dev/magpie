package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkbuddyWinExeCustomFolder(t *testing.T) {
	root := t.TempDir()
	custom := filepath.Join(root, "WorkBuddy", "WorkBuddyAI")
	os.MkdirAll(custom, 0o755)
	exe := filepath.Join(custom, "WorkBuddy.exe")
	os.WriteFile(exe, []byte("x"), 0o644)
	os.WriteFile(filepath.Join(custom, "Uninstall WorkBuddy.exe"), []byte("x"), 0o644)
	if got := workbuddyWinExe("workbuddy", nil, []string{custom}); got != exe {
		t.Fatalf("workbuddy: %q", got)
	}
	if got := workbuddyWinExe("workbuddy-ai", []string{filepath.Join(root, "none")}, []string{custom}); got != exe {
		t.Fatalf("workbuddy-ai fallback: %q", got)
	}
	ai := filepath.Join(root, "AI")
	os.MkdirAll(ai, 0o755)
	aiExe := filepath.Join(ai, "WorkBuddy AI.exe")
	os.WriteFile(aiExe, []byte("x"), 0o644)
	if got := workbuddyWinExe("workbuddy-ai", []string{ai}); got != aiExe {
		t.Fatalf("workbuddy-ai: %q", got)
	}
	// a folder holding both builds' programs: each build takes the exe
	// named for it
	both := filepath.Join(root, "Both")
	os.MkdirAll(both, 0o755)
	os.WriteFile(filepath.Join(both, "WorkBuddy.exe"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(both, "WorkBuddy AI.exe"), []byte("x"), 0o644)
	if got := workbuddyWinExe("workbuddy-ai", []string{both}); got != filepath.Join(both, "WorkBuddy AI.exe") {
		t.Fatalf("workbuddy-ai in a shared folder: %q", got)
	}
	if got := workbuddyWinExe("workbuddy", []string{both}); got != filepath.Join(both, "WorkBuddy.exe") {
		t.Fatalf("workbuddy in a shared folder: %q", got)
	}
	if got := workbuddyWinExe("workbuddy", []string{filepath.Join(root, "none")}); got != "" {
		t.Fatalf("none: %q", got)
	}
}
