package relayhome

import (
	"strings"
	"testing"
)

func TestSpecsAreTheTeamoList(t *testing.T) {
	want := []string{
		"codex-app", "claude-desktop", "claude", "codex", "antigravity",
		"workbuddy", "dsh", "gemini", "kimi", "opencode", "cherrystudio",
	}
	got := Specs()
	if len(got) != len(want) {
		t.Fatalf("%d specs, want %d", len(got), len(want))
	}
	for i, s := range got {
		if s.ID != want[i] {
			t.Errorf("%d: %s, want %s", i, s.ID, want[i])
		}
		if !strings.HasPrefix(s.Download, "https://") {
			t.Errorf("%s download %q", s.ID, s.Download)
		}
		if strings.Contains(strings.ToLower(s.Name+s.Download), "magpie") {
			t.Errorf("%s names magpie", s.ID)
		}
		if s.Config != "fields" && s.Config != "link" {
			t.Errorf("%s config %s", s.ID, s.Config)
		}
		if s.ID == "cherrystudio" && s.Config != "link" {
			t.Error("Cherry Studio's database is not written here")
		}
		if s.ID != "cherrystudio" && s.Config != "fields" {
			t.Errorf("%s is not restored by Disconnect", s.ID)
		}
	}
}
