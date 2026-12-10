package relayhome

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestSpecsAreTheTeamoList(t *testing.T) {
	want := []string{
		"codex-app", "claude-desktop", "claude", "codex", "antigravity",
		"workbuddy", "dsh", "gemini", "kimi", "opencode", "cherrystudio",
		"grok", "zcode", "cline", "qoder", "qoder-cn", "qwen", "droid",
		"hermes", "pi",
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

// Every card is an agent the signed rules know how to write, Grok Build
// and ZCode included. Connect writes the config those rules describe.
func TestEveryCardIsASignedAgent(t *testing.T) {
	b, err := os.ReadFile("../caps/agents.json")
	if err != nil {
		t.Fatal(err)
	}
	var agents []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(b, &agents); err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, a := range agents {
		known[a.ID] = true
	}
	for _, s := range Specs() {
		if !known[AgentID(s)] {
			t.Errorf("%s connects %s, which the signed rules do not wire", s.ID, AgentID(s))
		}
	}
	for _, id := range []string{"grok", "zcode"} {
		if !known[id] {
			t.Errorf("%s is a card the signed rules do not describe", id)
		}
	}
}
