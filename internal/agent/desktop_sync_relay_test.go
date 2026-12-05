//go:build relayonly

package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yetone/magpie/internal/gateway"
	"github.com/yetone/magpie/internal/provider"
)

// Connecting Claude Desktop and the startup catalog sync both call
// DesktopInferenceModels. With the relay's expanded effort rows that used
// to panic (index 43 of a 43-model catalog) and take the launcher down.
func TestClaudeDesktopConnectAndSyncWithEffortRows(t *testing.T) {
	home, p := desktopSandbox(t)
	models := make([]string, 43)
	for i := range models {
		models[i] = fmt.Sprintf("vendor/model-%02d", i)
	}
	if err := provider.Save(provider.Provider{ID: "x6-relay", Name: "X6", Chat: "http://127.0.0.1:1/v1", Key: "k", Models: models}); err != nil {
		t.Fatal(err)
	}
	var first string
	n := 0
	for _, e := range provider.Catalog() {
		if e.Provider == nil || e.Provider.ID != "x6-relay" {
			continue
		}
		if first == "" {
			first = e.ID
		}
		if n < 20 {
			if err := provider.SetModelEfforts(e.ID, []string{"low", "high", "max"}); err != nil {
				t.Fatal(err)
			}
		}
		n++
	}
	if n != 43 {
		t.Fatalf("catalog %d, want 43", n)
	}
	if err := gateway.SetDesktopTier("opus", first); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a := claudeDesktop(home)
	if err := a.Field("provider").Set(magpieID); err != nil {
		t.Fatal(err)
	}
	SyncCatalog()
	raw, err := os.ReadFile(p.prof)
	if err != nil {
		t.Fatal(err)
	}
	var prof map[string]any
	if err := json.Unmarshal(raw, &prof); err != nil {
		t.Fatal(err)
	}
	list, _ := prof["inferenceModels"].([]any)
	if len(list) <= 43 {
		t.Fatalf("inferenceModels %d, want one row per effort past 43", len(list))
	}
	high := false
	for _, item := range list {
		m, _ := item.(map[string]any)
		if strings.Contains(fmt.Sprint(m["labelOverride"]), " · High") {
			high = true
		}
	}
	if !high {
		t.Fatal("no · High row in the profile")
	}
	if desktopProfileID == desktopLegacyProfileID || strings.Contains(desktopProfileID, "6d6167706965") {
		t.Fatalf("profile id still magpie: %s", desktopProfileID)
	}
	meta := desktopJSON(t, p.meta)
	if meta["appliedId"] != desktopProfileID {
		t.Fatalf("applied %v", meta["appliedId"])
	}

	// an upgrade still pointing at the old magpie hex id
	legacy := desktopLegacyProfileID
	if err := os.WriteFile(filepath.Join(p.library, legacy+".json"), []byte(`{"inferenceProvider":"gateway","inferenceGatewayBaseUrl":"http://127.0.0.1:3426"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	entries, _ := meta["entries"].([]any)
	entries = append(entries, map[string]any{"id": legacy, "name": "magpie"})
	b, _ := json.Marshal(map[string]any{"appliedId": legacy, "entries": entries})
	if err := os.WriteFile(p.meta, b, 0o644); err != nil {
		t.Fatal(err)
	}
	SyncCatalog()
	if _, err := os.Stat(filepath.Join(p.library, legacy+".json")); !os.IsNotExist(err) {
		t.Fatal("old magpie profile was kept")
	}
	meta = desktopJSON(t, p.meta)
	if meta["appliedId"] != desktopProfileID {
		t.Fatalf("after upgrade applied %v, want %s", meta["appliedId"], desktopProfileID)
	}
	if strings.Contains(fmt.Sprint(meta["entries"]), legacy) {
		t.Fatalf("entries still name the old id: %v", meta["entries"])
	}
}
